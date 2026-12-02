package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN20Show_explain_requestD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16835284)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN20Table_cache_instance25lock_and_check_contentionEjj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v16&int32(15) == int32(0) {
		v22 = int32(10)
		v24 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v22)
		v157 = v24 & v22
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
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
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
							if v77 != 0 {
								v83 = v35 | int32(-2147483648)
							} else {
								v83 = v35
							}
							v85 = v83
						} else {
							v85 = v35
						}
						v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
						if v28 != v90 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
							v94 = int32(12)
							if v27&v94 == v94 {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
								v123 = v34 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
								v126 = l0 + int32(16)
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
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
									v144 = int32(62)
								}
								v150 = v144
							} else {
								v104 = v28
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v107 == int32(0) {
									v117 = v104
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
									v123 = v34 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
									v126 = l0 + int32(16)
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
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
								if v77 != 0 {
									v83 = v35 | int32(-2147483648)
								} else {
									v83 = v35
								}
								v85 = v83
							} else {
								v85 = v35
							}
							v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
							if v28 != v90 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
								v94 = int32(12)
								if v27&v94 == v94 {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
									v123 = v34 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
									v126 = l0 + int32(16)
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
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
										v144 = int32(62)
									}
									v150 = v144
								} else {
									v104 = v28
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v107 == int32(0) {
										v117 = v104
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
										v123 = v34 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
										v126 = l0 + int32(16)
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
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
									if v77 != 0 {
										v83 = v35 | int32(-2147483648)
									} else {
										v83 = v35
									}
									v85 = v83
								} else {
									v85 = v35
								}
								v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
								if v28 != v90 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
									v94 = int32(12)
									if v27&v94 == v94 {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
										v123 = v34 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
										v126 = l0 + int32(16)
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
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
											v144 = int32(62)
										}
										v150 = v144
									} else {
										v104 = v28
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v107 == int32(0) {
											v117 = v104
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
											v126 = l0 + int32(16)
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
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
										if v77 != 0 {
											v83 = v35 | int32(-2147483648)
										} else {
											v83 = v35
										}
										v85 = v83
									} else {
										v85 = v35
									}
									v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
									if v28 != v90 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
										v94 = int32(12)
										if v27&v94 == v94 {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
											v126 = l0 + int32(16)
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
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v144 = int32(62)
											}
											v150 = v144
										} else {
											v104 = v28
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v107 == int32(0) {
												v117 = v104
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
												v126 = l0 + int32(16)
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
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v53) {
						v144 = int32(6)
						v150 = v144
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v53 + int32(1)
						v150 = int32(0)
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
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
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
										if v77 != 0 {
											v83 = v35 | int32(-2147483648)
										} else {
											v83 = v35
										}
										v85 = v83
									} else {
										v85 = v35
									}
									v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
									if v28 != v90 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
										v94 = int32(12)
										if v27&v94 == v94 {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
											v123 = v34 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
											v126 = l0 + int32(16)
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
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v144 = int32(62)
											}
											v150 = v144
										} else {
											v104 = v28
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v107 == int32(0) {
												v117 = v104
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
												v126 = l0 + int32(16)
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
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = l0 + int32(16)
											if v77 != 0 {
												v83 = v35 | int32(-2147483648)
											} else {
												v83 = v35
											}
											v85 = v83
										} else {
											v85 = v35
										}
										v90 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v28, v85|v28&int32(1073741824))
										if v28 != v90 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(0)
											v94 = int32(12)
											if v27&v94 == v94 {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
												v123 = v34 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
												v126 = l0 + int32(16)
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
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v144 = int32(62)
												}
												v150 = v144
											} else {
												v104 = v28
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v107 == int32(0) {
													v117 = v104
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
													v123 = v34 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
													v126 = l0 + int32(16)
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
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v53) {
							v144 = int32(6)
							v150 = v144
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v53 + int32(1)
							v150 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
					v104 = v28 & int32(1073741824)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v107 == int32(0) {
						v117 = v104
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120
						v123 = v34 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
						v126 = l0 + int32(16)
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
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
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
		v158 = F___pthread_mutex_lock(m, l0)
		mBase = m.M
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v161 = v159 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v161
		if v161 != int32(20000) {
			m.G0 = v8 + int32(32)
			return
		} else {
			v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749728, 0, 4)))
			if base.Ui32(l1) < base.Ui32(v166) {
				v170 = l1 + int32(1)
				v172 = base.AtomicRmwCmpxchg32(m, int32(0), int32(18768444), l1, v170)
				if v172 != l1 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
					m.G0 = v8 + int32(32)
					return
				} else {
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v170
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l2 + int32(1)
					v182 = base.I32_div_u_s(int32(2000000), v174+int32(20000))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v182
					F__Z21sql_print_informationPKcz(m, int32(8855703), v8)
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
						m.G0 = v8 + int32(32)
						return
					}
				}
			} else {
				v188 = int32(1)
				v190 = base.AtomicRmwXchg32_8u(m, int32(0), int32(27749892), v188)
				if v190&v188 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
					m.G0 = v8 + int32(32)
					return
				} else {
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = l2 + int32(1)
					v201 = base.I32_div_u_s(int32(2000000), v193+int32(20000))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v201
					F__Z17sql_print_warningPKcz(m, int32(8855507), v8+int32(16))
					mBase = m.M
					v207 = m.ExcPending
					if v207 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
						m.G0 = v8 + int32(32)
						return
					}
				}
			}
		}
	} else {
		v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v214 = v212 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v214
		if v214 != int32(80000) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
		}
		m.G0 = v8 + int32(32)
		return
	}
}
func F__ZN21Sql_cmd_analyze_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10352, 4)))
	if v4 != int32(5) {
		F__ZN3THD21give_protection_errorEv(m, l1)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9940, 4)))
		if v7 != 0 {
			F__ZN3THD21give_protection_errorEv(m, l1)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 4)))
			if v8 == int32(0) {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 324, 4)))
				v24 = int32(1)
				v25 = int32(0)
				v32 = F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m, l1, v19, v17+int32(3168), int32(16823024), int32(6), v24, v25, v25, v25, int32(10918), v25, v25, v24)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 324, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v19
					return v32
				}
			} else {
				F__ZN3THD21give_protection_errorEv(m, l1)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			}
		}
	}
}
func F__ZN21dict_foreign_set_freeD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v10 = v7 + int32(4)
	if v8 != v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = m.G0
	v14 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v40 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	if v20 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v20, v22)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v20, v24)
	mBase = m.M
	F___wrap_free(m, v21)
	mBase = m.M
	goto L12
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L8
L14:
	;
	F_dlfree(m, v20)
	mBase = m.M
	goto L13
L15:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v30 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v34 = F_malloc_usable_size(m, v20)
	mBase = m.M
	v37 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v34))
	goto L14
L17:
	;
	v41 = v40
	goto L20
L18:
	;
	goto L19
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v62 != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	goto L22
L21:
	;
	goto L19
L22:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v39, v41)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v47 != 0 {
		v41 = v47
		goto L20
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	return
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	goto L21
L29:
	;
	if v80 != v10 {
		v14 = v80
		goto L4
	} else {
		goto L39
	}
L30:
	;
	v63 = v62
	goto L33
L31:
	;
	goto L32
L32:
	;
	v71 = v14
	goto L36
L33:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v69 != 0 {
		v63 = v69
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v80 = v63
	goto L29
L36:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v71 != v77 {
		v71 = v76
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v80 = v76
	goto L29
L38:
	;
	goto L37
L39:
	;
	goto L5
}
func F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742772, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742776, 0, 4)))
	v15 = v13 * int32(50)
	v19 = v15 & int32(6)
	v26 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	goto L71
L5:
	;
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	goto L19
L8:
	;
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = v19
	goto L12
L10:
	;
	v43 = v15
	goto L11
L11:
	;
	if base.Ui32(v15) < base.Ui32(int32(8)) {
		goto L7
	} else {
		goto L15
	}
L12:
	;
	v41 = v33 - int32(1)
	if v41 != 0 {
		v33 = v41
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v43 = v15 & int32(-7)
	goto L11
L14:
	;
	goto L13
L15:
	;
	v51 = v43
	goto L16
L16:
	;
	v59 = v51 - int32(8)
	if v59 != 0 {
		v51 = v59
		goto L16
	} else {
		goto L18
	}
L17:
	;
	goto L7
L18:
	;
	goto L17
L19:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v74&int32(15) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	if v215 == int32(0) {
		goto L1
	} else {
		goto L69
	}
L22:
	;
	goto L20
L23:
	;
	v80 = int32(10)
	v82 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v80)
	v215 = v82 & v80
	goto L22
L24:
	;
	goto L25
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = v86 & int32(1073741823)
	v89 = m.G1
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	if v88 != v93 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v215 = v208
	goto L22
L27:
	;
	v208 = v202
	goto L26
L28:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v178
	v181 = v92 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v181
	v184 = l0 + int32(16)
	if v178 != v181 {
		goto L65
	} else {
		goto L66
	}
L29:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v165 == int32(0) {
		v175 = v162
		goto L28
	} else {
		goto L61
	}
L30:
	;
	v118 = int32(56)
	if v88 == int32(1073741822) {
		v202 = v118
		goto L27
	} else {
		goto L37
	}
L31:
	;
	if v85&int32(8) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if v85&int32(3) != int32(1) {
		goto L30
	} else {
		goto L35
	}
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if int32(0) <= v99 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v162 = v86 & int32(1073741824)
	goto L29
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v111) {
		v202 = int32(6)
		goto L27
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v111 + int32(1)
	v208 = int32(0)
	goto L26
L37:
	;
	if v88 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v85&int32(128) != 0 {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	if v86 == int32(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v208 = int32(10)
	goto L26
L42:
	;
	if v85&int32(4) != 0 {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 76, 4)))
	if v130 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v143 = v93
	goto L46
L46:
	;
	v148 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v86, v143|v86&int32(1073741824))
	if v86 != v148 {
		goto L53
	} else {
		goto L54
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 76, 4))) = int32(-12)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = l0 + int32(16)
	if v135 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v141 = v93 | int32(-2147483648)
	goto L52
L51:
	;
	v141 = v93
	goto L52
L52:
	;
	v143 = v141
	goto L46
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(0)
	v152 = int32(12)
	if v85&v152 == v152 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	if v85&int32(8) == int32(0) {
		v175 = v86
		goto L28
	} else {
		goto L60
	}
L56:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v156 != 0 {
		v202 = v118
		goto L27
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v208 = int32(10)
	goto L26
L59:
	;
	goto L58
L60:
	;
	v162 = v86
	goto L29
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = int32(0)
	if v85&int32(4) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v174 = int32(56)
	goto L64
L63:
	;
	v174 = int32(10)
	goto L64
L64:
	;
	v208 = v174
	goto L26
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178-int32(4))), 0, 4))) = v184
	goto L67
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 72, 4))) = v184
	v190 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 4))) = v190
	if v175 == v190 {
		v202 = v190
		goto L27
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v202 = int32(62)
	goto L27
L69:
	;
	v222 = v26 - int32(1)
	if v222 != 0 {
		v26 = v222
		goto L5
	} else {
		goto L70
	}
L70:
	;
	goto L6
L71:
	;
	v231 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	goto L72
L72:
	;
	goto L1
}
func F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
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
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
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
	var v180 int32
	_ = v180
	v3 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4162, 1))))
	if v11&int32(11) != 0 {
		v180 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v180
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 872, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L10
	}
L5:
	;
	v180 = int32(1)
	goto L1
L6:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v168
	goto L5
L7:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 112, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L3
	} else {
		goto L31
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v32
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 248, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v83)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L27
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v93 = l0 + int32(16)
	goto L7
L10:
	;
	if v26 != int32(1) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 872, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L3
	} else {
		goto L15
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 396, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L18
	}
L13:
	;
	if v22 != int32(18767816) {
		goto L9
	} else {
		goto L17
	}
L14:
	;
	if v22 == int32(18767576) {
		goto L12
	} else {
		goto L16
	}
L15:
	;
	switch v32 - int32(59) {
	case 0:
		goto L13
	case 1:
		goto L14
	default:
		goto L9
	}
L16:
	;
	goto L9
L17:
	;
	goto L12
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 112, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v44)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	if v48 != 0 {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 396, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v56)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(int32(14)) < base.Ui32(v60) {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if int32(1)<<(uint(v60)%32)&int32(21632) == int32(0) {
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 152, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 97, 1))))
	if v71&int32(64) != 0 {
		goto L8
	} else {
		goto L26
	}
L26:
	;
	goto L9
L27:
	;
	if v86 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v93 = l0 + int32(16)
	goto L7
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v103
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 248, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L3
	} else {
		goto L48
	}
L30:
	;
	v148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v148
	return v148
L31:
	;
	if v97 != int32(1) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 872, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L3
	} else {
		goto L36
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 84, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 396, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, v112)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L3
	} else {
		goto L39
	}
L34:
	;
	if v22 != int32(18767816) {
		goto L30
	} else {
		goto L38
	}
L35:
	;
	if v22 == int32(18767576) {
		goto L33
	} else {
		goto L37
	}
L36:
	;
	switch v103 - int32(59) {
	case 0:
		goto L34
	case 1:
		goto L35
	default:
		goto L30
	}
L37:
	;
	goto L30
L38:
	;
	goto L33
L39:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 112, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32) int32)(m, v115)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	if v119 != 0 {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 396, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v112)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 92, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 28, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, v127)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if base.Ui32(int32(14)) < base.Ui32(v131) {
		goto L30
	} else {
		goto L45
	}
L45:
	;
	if int32(1)<<(uint(v131)%32)&int32(21632) == int32(0) {
		goto L30
	} else {
		goto L46
	}
L46:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 152, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 97, 1))))
	if v142&int32(64) != 0 {
		goto L29
	} else {
		goto L47
	}
L47:
	;
	goto L30
L48:
	;
	if v157 == int32(0) {
		v180 = v3
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 896, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L3
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v165
	goto L5
}
func F__ZN22Histogram_json_builder8finalizeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v8 = l0 + int32(88)
	F__ZN11Json_writer9end_arrayEv(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		F__ZN11Json_writer10end_objectEv(m, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
			if v15 == int32(0) {
				v41 = int32(8951523)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
				v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return
				} else {
					return
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
				if v20 == int32(0) {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v19)), 0, 1))))
					if v24 == int32(0) {
						v41 = v15
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
						v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							return
						}
					} else {
						v28 = l0 + int32(196)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
						if base.Ui32(v29) <= base.Ui32(v19) {
							v33 = F__ZN13Binary_string11realloc_rawEm(m, v28, v19+int32(1))
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return
							} else {
								if v33 != 0 {
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									v36 = v35
									v38 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v19)), 0, 1))) = uint8(v38)
								}
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
								v41 = v40
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
								v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v36 = v15
							v38 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v19)), 0, 1))) = uint8(v38)
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							v41 = v40
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
							v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v28 = l0 + int32(196)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
					if base.Ui32(v29) <= base.Ui32(v19) {
						v33 = F__ZN13Binary_string11realloc_rawEm(m, v28, v19+int32(1))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							if v33 != 0 {
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
								v36 = v35
								v38 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v19)), 0, 1))) = uint8(v38)
							}
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							v41 = v40
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
							v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v36 = v15
						v38 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v19)), 0, 1))) = uint8(v38)
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v41 = v40
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
						v48 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, v14+int32(8), v41, v44)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN22select_union_recursive27reset_for_next_ps_executionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v7, int32(24))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	return
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v15 = F__ZN7handler18ha_delete_all_rowsEv(m, v14)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v17, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 528, 1))))
	if v23 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 340, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v26, int32(24))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	v37 = v22
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v38, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v34 = F__ZN7handler18ha_delete_all_rowsEv(m, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v37 = v36
	goto L13
L16:
	;
	goto L10
L17:
	;
	v46 = v43
	v47 = v42
	goto L20
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = int32(0)
	return
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 148, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 528, 1))))
	if v50 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 340, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32) int32)(m, v53, int32(24))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 220, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 160, 4))) = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v71 != 0 {
		v46 = v71
		v47 = v70
		goto L20
	} else {
		goto L27
	}
L25:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v60 = F__ZN7handler18ha_delete_all_rowsEv(m, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L21
}
func F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1213, 1))))
	if v12 != int32(1) {
		v32 = v11 + int32(8)
	} else {
		v16 = v11 + int32(272)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 496, 4)))
		if v17 != 0 {
			v32 = v16
		} else {
			v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 528, 4))))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 272, 8)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 312, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 304, 4)))
			if v18 == v19+base.I64_extend_i32_s(v20-v21) {
				v32 = v11 + int32(8)
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 500, 1))))
				if v26&int32(10) != 0 {
					v32 = v16
				} else {
					v32 = v11 + int32(8)
				}
			}
		}
	}
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = int32(1)
	v36 = F_my_b_flush_io_cache(m, v32, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		if v36 != 0 {
			v187 = v34
			m.G0 = v9 + int32(16)
			return v187
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
			v42 = F_my_sync(m, v40, int32(0))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				if v42 != 0 {
					v187 = v34
					m.G0 = v9 + int32(16)
					return v187
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
					v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
					if v48 == int32(2) {
						v51 = int32(40)
					} else {
						v51 = int32(16)
					}
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v51)), 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
					v58 = int32(0)
					v60 = F_my_chsize(m, v44, v45+base.I64_extend_i32_s(v53-v54), v58, v58)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 10676, 4)))
						if v62 == int32(0) {
							v77 = F___pthread_mutex_lock(m, int32(27464524))
							mBase = m.M
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
							if v79 == int32(1) {
								v95 = F___pthread_mutex_unlock(m, int32(27464524))
								mBase = m.M
								v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v187 = v96
									m.G0 = v9 + int32(16)
									return v187
								}
							} else {
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
								if v83 != 0 {
									v95 = F___pthread_mutex_unlock(m, int32(27464524))
									mBase = m.M
									v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v187 = v96
										m.G0 = v9 + int32(16)
										return v187
									}
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 232, 4)))
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4)))
									if v88 == int32(255) {
										v91 = v86
									} else {
										v91 = v88
									}
									if v84 == v91 {
										v99 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))) = uint8(v99)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4))) = l0
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4))) = v32
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
										v107 = int32(1)
										v112 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v107, v9+int32(15), v107)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											return int32(0)
										} else {
											if v112 != 0 {
												v115 = F___pthread_mutex_unlock(m, int32(27464524))
												mBase = m.M
												v187 = v107
												m.G0 = v9 + int32(16)
												return v187
											} else {
												v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))))
												if v117 == int32(0) {
													v121 = F___pthread_mutex_unlock(m, int32(27464524))
													mBase = m.M
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
													if v122 == int32(1) {
														F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
														mBase = m.M
														v126 = m.ExcPending
														if v126 != 0 {
															return int32(0)
														} else {
															v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
															mBase = m.M
															v128 = m.ExcPending
															if v128 != 0 {
																return int32(0)
															} else {
																v187 = v127
																m.G0 = v9 + int32(16)
																return v187
															}
														}
													} else {
														v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															return int32(0)
														} else {
															v187 = v127
															m.G0 = v9 + int32(16)
															return v187
														}
													}
												} else {
													v129 = int32(0)
													v131 = int32(2)
													v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
													v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
													if v135 == v131 {
														v138 = int32(40)
													} else {
														v138 = int32(16)
													}
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v138)), 0, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
													v146 = F_reinit_io_cache(m, int32(27465288), v131, v132+base.I64_extend_i32_s(v140-v141), int32(1))
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return int32(0)
													} else {
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
														v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8)))
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
														if v154 == int32(2) {
															v157 = int32(40)
														} else {
															v157 = int32(16)
														}
														v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v157)), 0, 4)))
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
														v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
														v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 256, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8))) = v151 + (base.I64_extend_i32_s(v159-v160) + (v163 - v164))
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
														v171 = F_my_close(m, v169, int32(0))
														mBase = m.M
														v172 = m.ExcPending
														if v172 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4))) = int32(-1)
															F__ZN17binlog_cache_data5resetEv(m, v32)
															mBase = m.M
															v176 = m.ExcPending
															if v176 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
																F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m, l0, l0, int32(1))
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	return int32(0)
																} else {
																	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																	if v182 != int32(1) {
																		v187 = v129
																		m.G0 = v9 + int32(16)
																		return v187
																	} else {
																		F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																		mBase = m.M
																		v186 = m.ExcPending
																		if v186 != 0 {
																			return int32(0)
																		} else {
																			v187 = v129
																			m.G0 = v9 + int32(16)
																			return v187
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
										v95 = F___pthread_mutex_unlock(m, int32(27464524))
										mBase = m.M
										v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v187 = v96
											m.G0 = v9 + int32(16)
											return v187
										}
									}
								}
							}
						} else {
							v66 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v62, int32(88), 4)))))
							if v66 != 0 {
								v67 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v62, v33)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									v75 = v67
									if v75 != 0 {
										v187 = v34
										m.G0 = v9 + int32(16)
										return v187
									} else {
										v77 = F___pthread_mutex_lock(m, int32(27464524))
										mBase = m.M
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
										if v79 == int32(1) {
											v95 = F___pthread_mutex_unlock(m, int32(27464524))
											mBase = m.M
											v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int32(0)
											} else {
												v187 = v96
												m.G0 = v9 + int32(16)
												return v187
											}
										} else {
											v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
											if v83 != 0 {
												v95 = F___pthread_mutex_unlock(m, int32(27464524))
												mBase = m.M
												v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v187 = v96
													m.G0 = v9 + int32(16)
													return v187
												}
											} else {
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 232, 4)))
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4)))
												if v88 == int32(255) {
													v91 = v86
												} else {
													v91 = v88
												}
												if v84 == v91 {
													v99 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))) = uint8(v99)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4))) = l0
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4))) = v32
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
													v107 = int32(1)
													v112 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v107, v9+int32(15), v107)
													mBase = m.M
													v113 = m.ExcPending
													if v113 != 0 {
														return int32(0)
													} else {
														if v112 != 0 {
															v115 = F___pthread_mutex_unlock(m, int32(27464524))
															mBase = m.M
															v187 = v107
															m.G0 = v9 + int32(16)
															return v187
														} else {
															v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))))
															if v117 == int32(0) {
																v121 = F___pthread_mutex_unlock(m, int32(27464524))
																mBase = m.M
																v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																if v122 == int32(1) {
																	F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																	mBase = m.M
																	v126 = m.ExcPending
																	if v126 != 0 {
																		return int32(0)
																	} else {
																		v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			v187 = v127
																			m.G0 = v9 + int32(16)
																			return v187
																		}
																	}
																} else {
																	v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		v187 = v127
																		m.G0 = v9 + int32(16)
																		return v187
																	}
																}
															} else {
																v129 = int32(0)
																v131 = int32(2)
																v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
																v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																if v135 == v131 {
																	v138 = int32(40)
																} else {
																	v138 = int32(16)
																}
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v138)), 0, 4)))
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																v146 = F_reinit_io_cache(m, int32(27465288), v131, v132+base.I64_extend_i32_s(v140-v141), int32(1))
																mBase = m.M
																v147 = m.ExcPending
																if v147 != 0 {
																	return int32(0)
																} else {
																	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
																	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8)))
																	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																	if v154 == int32(2) {
																		v157 = int32(40)
																	} else {
																		v157 = int32(16)
																	}
																	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v157)), 0, 4)))
																	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
																	v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 256, 4))))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8))) = v151 + (base.I64_extend_i32_s(v159-v160) + (v163 - v164))
																	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																	v171 = F_my_close(m, v169, int32(0))
																	mBase = m.M
																	v172 = m.ExcPending
																	if v172 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4))) = int32(-1)
																		F__ZN17binlog_cache_data5resetEv(m, v32)
																		mBase = m.M
																		v176 = m.ExcPending
																		if v176 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
																			F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m, l0, l0, int32(1))
																			mBase = m.M
																			v181 = m.ExcPending
																			if v181 != 0 {
																				return int32(0)
																			} else {
																				v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																				if v182 != int32(1) {
																					v187 = v129
																					m.G0 = v9 + int32(16)
																					return v187
																				} else {
																					F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																					mBase = m.M
																					v186 = m.ExcPending
																					if v186 != 0 {
																						return int32(0)
																					} else {
																						v187 = v129
																						m.G0 = v9 + int32(16)
																						return v187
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
													v95 = F___pthread_mutex_unlock(m, int32(27464524))
													mBase = m.M
													v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
													mBase = m.M
													v97 = m.ExcPending
													if v97 != 0 {
														return int32(0)
													} else {
														v187 = v96
														m.G0 = v9 + int32(16)
														return v187
													}
												}
											}
										}
									}
								}
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4)))
								if v69 == int32(0) {
									v77 = F___pthread_mutex_lock(m, int32(27464524))
									mBase = m.M
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
									if v79 == int32(1) {
										v95 = F___pthread_mutex_unlock(m, int32(27464524))
										mBase = m.M
										v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v187 = v96
											m.G0 = v9 + int32(16)
											return v187
										}
									} else {
										v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
										if v83 != 0 {
											v95 = F___pthread_mutex_unlock(m, int32(27464524))
											mBase = m.M
											v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int32(0)
											} else {
												v187 = v96
												m.G0 = v9 + int32(16)
												return v187
											}
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 232, 4)))
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4)))
											if v88 == int32(255) {
												v91 = v86
											} else {
												v91 = v88
											}
											if v84 == v91 {
												v99 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))) = uint8(v99)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4))) = l0
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4))) = v32
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
												v107 = int32(1)
												v112 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v107, v9+int32(15), v107)
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													return int32(0)
												} else {
													if v112 != 0 {
														v115 = F___pthread_mutex_unlock(m, int32(27464524))
														mBase = m.M
														v187 = v107
														m.G0 = v9 + int32(16)
														return v187
													} else {
														v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))))
														if v117 == int32(0) {
															v121 = F___pthread_mutex_unlock(m, int32(27464524))
															mBase = m.M
															v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
															if v122 == int32(1) {
																F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																mBase = m.M
																v126 = m.ExcPending
																if v126 != 0 {
																	return int32(0)
																} else {
																	v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		v187 = v127
																		m.G0 = v9 + int32(16)
																		return v187
																	}
																}
															} else {
																v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																mBase = m.M
																v128 = m.ExcPending
																if v128 != 0 {
																	return int32(0)
																} else {
																	v187 = v127
																	m.G0 = v9 + int32(16)
																	return v187
																}
															}
														} else {
															v129 = int32(0)
															v131 = int32(2)
															v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
															if v135 == v131 {
																v138 = int32(40)
															} else {
																v138 = int32(16)
															}
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v138)), 0, 4)))
															v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
															v146 = F_reinit_io_cache(m, int32(27465288), v131, v132+base.I64_extend_i32_s(v140-v141), int32(1))
															mBase = m.M
															v147 = m.ExcPending
															if v147 != 0 {
																return int32(0)
															} else {
																v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
																v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8)))
																v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																if v154 == int32(2) {
																	v157 = int32(40)
																} else {
																	v157 = int32(16)
																}
																v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v157)), 0, 4)))
																v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
																v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 256, 4))))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8))) = v151 + (base.I64_extend_i32_s(v159-v160) + (v163 - v164))
																v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																v171 = F_my_close(m, v169, int32(0))
																mBase = m.M
																v172 = m.ExcPending
																if v172 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4))) = int32(-1)
																	F__ZN17binlog_cache_data5resetEv(m, v32)
																	mBase = m.M
																	v176 = m.ExcPending
																	if v176 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
																		F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m, l0, l0, int32(1))
																		mBase = m.M
																		v181 = m.ExcPending
																		if v181 != 0 {
																			return int32(0)
																		} else {
																			v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																			if v182 != int32(1) {
																				v187 = v129
																				m.G0 = v9 + int32(16)
																				return v187
																			} else {
																				F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																				mBase = m.M
																				v186 = m.ExcPending
																				if v186 != 0 {
																					return int32(0)
																				} else {
																					v187 = v129
																					m.G0 = v9 + int32(16)
																					return v187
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
												v95 = F___pthread_mutex_unlock(m, int32(27464524))
												mBase = m.M
												v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v187 = v96
													m.G0 = v9 + int32(16)
													return v187
												}
											}
										}
									}
								} else {
									F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, v33)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4)))
										v75 = v74
										if v75 != 0 {
											v187 = v34
											m.G0 = v9 + int32(16)
											return v187
										} else {
											v77 = F___pthread_mutex_lock(m, int32(27464524))
											mBase = m.M
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
											if v79 == int32(1) {
												v95 = F___pthread_mutex_unlock(m, int32(27464524))
												mBase = m.M
												v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v187 = v96
													m.G0 = v9 + int32(16)
													return v187
												}
											} else {
												v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
												if v83 != 0 {
													v95 = F___pthread_mutex_unlock(m, int32(27464524))
													mBase = m.M
													v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
													mBase = m.M
													v97 = m.ExcPending
													if v97 != 0 {
														return int32(0)
													} else {
														v187 = v96
														m.G0 = v9 + int32(16)
														return v187
													}
												} else {
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 232, 4)))
													v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4)))
													if v88 == int32(255) {
														v91 = v86
													} else {
														v91 = v88
													}
													if v84 == v91 {
														v99 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))) = uint8(v99)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4))) = l0
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4))) = v32
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
														v107 = int32(1)
														v112 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v107, v9+int32(15), v107)
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															return int32(0)
														} else {
															if v112 != 0 {
																v115 = F___pthread_mutex_unlock(m, int32(27464524))
																mBase = m.M
																v187 = v107
																m.G0 = v9 + int32(16)
																return v187
															} else {
																v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27468740, 0, 1))))
																if v117 == int32(0) {
																	v121 = F___pthread_mutex_unlock(m, int32(27464524))
																	mBase = m.M
																	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																	if v122 == int32(1) {
																		F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																		mBase = m.M
																		v126 = m.ExcPending
																		if v126 != 0 {
																			return int32(0)
																		} else {
																			v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				return int32(0)
																			} else {
																				v187 = v127
																				m.G0 = v9 + int32(16)
																				return v187
																			}
																		}
																	} else {
																		v127 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			v187 = v127
																			m.G0 = v9 + int32(16)
																			return v187
																		}
																	}
																} else {
																	v129 = int32(0)
																	v131 = int32(2)
																	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
																	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																	if v135 == v131 {
																		v138 = int32(40)
																	} else {
																		v138 = int32(16)
																	}
																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v138)), 0, 4)))
																	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																	v146 = F_reinit_io_cache(m, int32(27465288), v131, v132+base.I64_extend_i32_s(v140-v141), int32(1))
																	mBase = m.M
																	v147 = m.ExcPending
																	if v147 != 0 {
																		return int32(0)
																	} else {
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468732, 0, 4)))
																		v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
																		v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8)))
																		v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
																		if v154 == int32(2) {
																			v157 = int32(40)
																		} else {
																			v157 = int32(16)
																		}
																		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v157)), 0, 4)))
																		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
																		v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
																		v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 256, 4))))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 3824, 8))) = v151 + (base.I64_extend_i32_s(v159-v160) + (v163 - v164))
																		v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4)))
																		v171 = F_my_close(m, v169, int32(0))
																		mBase = m.M
																		v172 = m.ExcPending
																		if v172 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4))) = int32(-1)
																			F__ZN17binlog_cache_data5resetEv(m, v32)
																			mBase = m.M
																			v176 = m.ExcPending
																			if v176 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
																				F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m, l0, l0, int32(1))
																				mBase = m.M
																				v181 = m.ExcPending
																				if v181 != 0 {
																					return int32(0)
																				} else {
																					v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
																					if v182 != int32(1) {
																						v187 = v129
																						m.G0 = v9 + int32(16)
																						return v187
																					} else {
																						F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v106)
																						mBase = m.M
																						v186 = m.ExcPending
																						if v186 != 0 {
																							return int32(0)
																						} else {
																							v187 = v129
																							m.G0 = v9 + int32(16)
																							return v187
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
														v95 = F___pthread_mutex_unlock(m, int32(27464524))
														mBase = m.M
														v96 = F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m, l0)
														mBase = m.M
														v97 = m.ExcPending
														if v97 != 0 {
															return int32(0)
														} else {
															v187 = v96
															m.G0 = v9 + int32(16)
															return v187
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
func F__ZN23Frame_positional_cursorD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(17023368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17024264)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v9 != 0 {
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v12 == int32(0) {
				return l0
			} else {
				F_end_slave_io_cache(m, v12)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					F_my_free(m, v17)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v12 == int32(0) {
			return l0
		} else {
			F_end_slave_io_cache(m, v12)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				F_my_free(m, v17)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN23Gis_geometry_collection13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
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
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = l1
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v158 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v158
L2:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v33 = m.G1
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(372))), 0, 4)))
	goto L7
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = v19
	goto L3
L5:
	;
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = int32(8)
	v32 = int32(base.Ui32((v20^base.I32_rotr(v20, int32(16)))&int32(-16711936))>>(uint(v26)%32)) ^ base.I32_rotr(v20, v26)
	goto L3
L7:
	;
	v38 = F__Z19check_stack_overrunP3THDlPh(m, v36, int32(16000))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v38 != 0 {
		v158 = v6
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v42 = int32(4)
	v43 = l4 + v42
	v46 = F__ZN13Binary_string7reserveEmm(m, v43, v42, int32(512))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	if v46 != 0 {
		v158 = v6
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49)), 0, 4))) = v32
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v53 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v52 + v53
	v57 = l1 + v53
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v61 = v57
	v63 = v32
	v65 = l2 - int32(4)
	goto L16
L14:
	;
	v140 = v57
	goto L15
L15:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v158 = v140 - v150
	goto L1
L16:
	;
	if base.Ui32(v65) < base.Ui32(int32(5)) {
		v158 = v6
		goto L1
	} else {
		goto L18
	}
L17:
	;
	v140 = v136
	goto L15
L18:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v73) {
		v158 = v6
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v78 = F__ZN13Binary_string7reserveEmm(m, v43, int32(5), int32(512))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	if v78 != 0 {
		v158 = v6
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v82 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v81 + v82
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v85)), 0, 1))) = uint8(v82)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v80 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v90)), 0, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v107 + int32(4)
	if base.Ui32(v105-int32(8)) < base.Ui32(int32(-7)) {
		v158 = v6
		goto L1
	} else {
		goto L26
	}
L23:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1, 4)))
	v105 = v92
	goto L22
L24:
	;
	goto L25
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1, 4)))
	v99 = int32(8)
	v105 = int32(base.Ui32((v93^base.I32_rotr(v93, int32(16)))&int32(-16711936))>>(uint(v99)%32)) ^ base.I32_rotr(v93, v99)
	goto L22
L26:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105<<(uint(int32(2))%32))), 18559024, 4)))
	if v117 == int32(0) {
		v158 = v6
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	if v121 == int32(0) {
		v158 = v6
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v125 = int32(5)
	v126 = v61 + v125
	v128 = v65 - v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 20, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v121, v126, v128, v80, l4)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	if v131 == int32(0) {
		v158 = v6
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v136 = v131 + v126
	v138 = v63 - int32(1)
	if v138 != 0 {
		v61 = v136
		v63 = v138
		v65 = v128 - v131
		goto L16
	} else {
		goto L32
	}
L32:
	;
	goto L17
}
func F__ZN24Duplicate_weedout_picker13set_from_prevEP8POSITION(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 1))))
	if v3 == int32(1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v14 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v14)
			return
		}
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v12
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v14)
		return
	}
}
func F__ZN24Duplicate_weedout_picker9set_emptyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	return
}
func F__ZN25Frame_unbounded_followingD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023392)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v10 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023368)
	goto L13
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	m.T0[v20].(func(*base.Module, int32))(m, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v18 != int32(18584248) {
		v14 = v18
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	return
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v38 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v38)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN25Frame_unbounded_preceding14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = l1
	return
}
func F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v15
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v25 << (uint(int32(2)) % 32) & int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v37)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v42, v43+v44)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	m.G0 = v10 + int32(16)
	return v150
L6:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v115 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L7:
	;
	if v48 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	goto L9
L9:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32) int32)(m, v59, v10+int32(12))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	if v64 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v64 != int32(137) {
		v150 = v64
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
	m.T0[v72].(func(*base.Module, int32))(m, v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	v68 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v68)
	goto L6
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v75 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v100, v101+v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L24
	}
L18:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4))) = v10 + int32(12)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	m.T0[v96].(func(*base.Module, int32))(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L23
	}
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1076, 4)))
	if v79 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32) int32)(m, v75, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v83 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	goto L17
L24:
	;
	if v106 != 0 {
		goto L9
	} else {
		goto L25
	}
L25:
	;
	goto L10
L26:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 32, 4)))
	m.T0[v120].(func(*base.Module, int32))(m, v118)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 20, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32) int32)(m, v124)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v124)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v136 = v125 + v126
	v137 = base.I32_div_u_s(v130, v136)
	F_my_qsort2(m, v134, v137, v136, int32(15077), v127)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, v143)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v146 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v148 = int32(0)
	goto L36
L35:
	;
	v148 = int32(137)
	goto L36
L36:
	;
	v150 = v148
	goto L5
}
func F__ZN25Rowid_filter_sorted_array8elementsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	return v2
}
func F__ZN25Show_create_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v22 int32
	_ = v22
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v17 != 0 {
		v156 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(48)
	return v156
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 244, 4)))
	if v19 == int32(0) {
		v156 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v22)
	if l2 <= int32(1304) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v152)
	v156 = v146
	goto L1
L5:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 244, 4)))
	if v123 != 0 {
		goto L40
	} else {
		goto L41
	}
L6:
	;
	if l2 != int32(1054) {
		v146 = v8
		goto L4
	} else {
		goto L39
	}
L7:
	;
	v146 = int32(1)
	goto L4
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	if v38 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	switch l2 - int32(1142) {
	case 0:
		goto L8
	case 1:
		goto L7
	case 2, 3:
		v146 = v8
		goto L4
	case 4:
		goto L5
	default:
		goto L6
	}
L10:
	;
	goto L11
L11:
	;
	if l2 <= int32(1369) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if l2 == int32(1305) {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if l2 == int32(1370) {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	if l2 == int32(1345) {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v146 = v8
	goto L4
L17:
	;
	if l2 == int32(1932) {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v146 = v8
	goto L4
L19:
	;
	v80 = v38
	goto L21
L20:
	;
	v39 = int32(20)
	v40 = l0 + v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = v40
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 244, 4)))
	if v44 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v84 == int32(0) {
		v107 = v83
		v108 = v84
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v45 = int32(380)
	goto L24
L23:
	;
	v45 = v39
	goto L24
L24:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v45)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 568, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1688, 4)))
	if v44 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v57 = int32(388)
	goto L27
L26:
	;
	v57 = int32(28)
	goto L27
L27:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v57)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(16))), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v51 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8721949)
	v69 = F_my_snprintf(m, v40, int32(512), v50, v14)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	v80 = v73
	goto L21
L30:
	;
	if v108-v107 == int32(0) {
		v146 = v8
		goto L4
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	if v83 != v84 {
		v107 = v83
		v108 = v84
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v88 = int32(1)
	v92 = v80 + v88
	v93 = l5 + v88
	goto L34
L34:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v97 == int32(0) {
		v107 = v96
		v108 = v97
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v107 = v96
	v108 = v97
	goto L31
L36:
	;
	v100 = int32(1)
	if v96 == v97 {
		v92 = v92 + v100
		v93 = v93 + v100
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	goto L7
L39:
	;
	goto L5
L40:
	;
	v124 = int32(380)
	goto L42
L41:
	;
	v124 = int32(20)
	goto L42
L42:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v124)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1424, 4)))
	if v123 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v132 = int32(388)
	goto L45
L44:
	;
	v132 = int32(28)
	goto L45
L45:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v132)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v126
	v137 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v137, int32(1356), v129, v14+int32(32))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v146 = v137
	goto L4
}
func F__ZN25Sj_materialization_picker9check_qepEP4JOINjyPK13st_join_tablePdS5_PyP16sj_strategy_enumP8POSITION(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 float64
	_ = v180
	var v181 float64
	_ = v181
	var v183 float64
	_ = v183
	var v184 float64
	_ = v184
	var v185 float64
	_ = v185
	var v186 float64
	_ = v186
	var v188 float64
	_ = v188
	var v192 float64
	_ = v192
	var v194 float64
	_ = v194
	var v198 float64
	_ = v198
	var v200 float64
	_ = v200
	var v204 float64
	_ = v204
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v214 int32
	_ = v214
	var v220 float64
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 float64
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v284 int32
	_ = v284
	var v285 int64
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v342 float64
	_ = v342
	var v345 float64
	_ = v345
	var v347 float64
	_ = v347
	var v348 float64
	_ = v348
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v361 int64
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v387 int64
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v428 int64
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int64
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int64
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int64
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v470 int64
	_ = v470
	var v474 int32
	_ = v474
	var v478 int64
	_ = v478
	var v499 float64
	_ = v499
	var v500 float64
	_ = v500
	var v501 float64
	_ = v501
	var v503 int32
	_ = v503
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v505 int64
	_ = v505
	var v507 int32
	_ = v507
	var v532 int32
	_ = v532
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560, v560__h uint64
	_, _ = v560, v560__h
	var v561 int64
	_ = v561
	var v563 int32
	_ = v563
	var v588 int32
	_ = v588
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v627 float64
	_ = v627
	var v631 float64
	_ = v631
	var v633 float64
	_ = v633
	var v637 float64
	_ = v637
	var v639 float64
	_ = v639
	var v643 float64
	_ = v643
	var v645 float64
	_ = v645
	var v649 float64
	_ = v649
	var v650 int32
	_ = v650
	var v663 int32
	_ = v663
	var v665 float64
	_ = v665
	var v669 float64
	_ = v669
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 float64
	_ = v686
	var v688 float64
	_ = v688
	var v692 float64
	_ = v692
	var v693 float64
	_ = v693
	var v695 float64
	_ = v695
	var v699 float64
	_ = v699
	var v706 int64
	_ = v706
	var v708 int32
	_ = v708
	var v714 float64
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 float64
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int64
	_ = v723
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v765 int32
	_ = v765
	var v766 int64
	_ = v766
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v803 int32
	_ = v803
	var v838 int32
	_ = v838
	v25 = m.G0
	v27 = v25 - int32(624)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(668))), 0, 4)))
	if v32 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v27 + int32(624)
	return v838
L2:
	;
	v838 = int32(1)
	goto L1
L3:
	;
	v284 = int32(0)
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v285 == int64(0) {
		v838 = v284
		goto L1
	} else {
		goto L60
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
	if v35 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(440))), 0, 8)))
	v44 = v42 ^ int64(-1)
	if v38&(l3&v44) != int64(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 600, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 93, 1))))
	if v50&int32(8) == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v61 = base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v38))
	if base.Ui32(int32(2)) <= base.Ui32(v61) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	v67 = int32(296)
	v85 = v66 + l2*v67 - v67
	v86 = v61 - int32(1)
	goto L11
L9:
	;
	goto L10
L10:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 56, 8)))
	v128 = v127 | v38
	if v128&v44&l3 != int64(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 668, 4)))
	if v97 != v32 {
		goto L3
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v102 = v86 - int32(1)
	if v102 != 0 {
		v85 = v85 - int32(296)
		v86 = v102
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4)))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 278, 1))))
	if v134 != int32(1) {
		goto L3
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	goto L19
L18:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v128 | v137
	goto L3
L19:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10300, 4)))
	if v142 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 312, 4))) = int32(16257352)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 4)))
	if v246 == int32(0) {
		goto L2
	} else {
		goto L53
	}
L21:
	;
	v233 = int32(m.ExcTag)
	v234 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v239 = F__ZN18Json_writer_objectD2Ev(m, v27+int32(312))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L51
	} else {
		goto L52
	}
L22:
	;
	v171 = l2 - v141
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v171 < v172 {
		goto L36
	} else {
		goto L37
	}
L23:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 1))) = uint8(v152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 312, 4))) = int32(16257352)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 320, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 4))) = v156
	if v156 == v152 {
		goto L22
	} else {
		goto L28
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 36, 4)))
	if v143 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v146 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 1))) = uint8(v146)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 312, 4))) = int32(16257352)
	goto L22
L27:
	;
	goto L26
L28:
	;
	goto L29
L29:
	;
	F__ZN11Json_writer12start_objectEv(m, v156)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v164 = F__ZN11Json_writer10add_memberEPKc(m, v156, int32(8415121))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L21
	} else {
		goto L33
	}
L31:
	;
	goto L21
L32:
	;
	goto L30
L33:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 320, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v166, int32(8554534))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L21
	} else {
		goto L34
	}
L34:
	;
	goto L22
L35:
	;
	v185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 8)))
	v186 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 8)))
	v188 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v188, v186), v183) != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v183 = float64(1)
	v184 = float64(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	v179 = v176 + v171*int32(296)
	v180 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 64, 8)))
	v181 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 72, 8)))
	v183 = v180
	v184 = v181
	goto L35
L39:
	;
	v192 = base.F64_mul(v183, v186)
	goto L41
L40:
	;
	v192 = v188
	goto L41
L41:
	;
	v194 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v194, v192), v185) != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v198 = base.F64_add(v185, v192)
	goto L44
L43:
	;
	v198 = v194
	goto L44
L44:
	;
	v200 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v200, v198), v184) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v204 = base.F64_add(v184, v198)
	goto L47
L46:
	;
	v204 = v200
	goto L47
L47:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v204
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v183
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(668))), 0, 4)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(4)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 4)))
	if v214 == int32(0) {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v220 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v221 = F__ZN18Json_writer_object3addEPKcd(m, v27+int32(312), int32(8458825), v220)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L21
	} else {
		goto L49
	}
L49:
	;
	v224 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	v225 = F__ZN18Json_writer_object3addEPKcd(m, v221, int32(8436255), v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L21
	} else {
		goto L50
	}
L50:
	;
	goto L20
L51:
	;
	return int32(0)
L52:
	;
	{
		m.ExcTag = uint32(v233)
		m.ExcVals[0] = uint64(v234)
		m.ExcPending = 1
	}
	goto L51
L53:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 1))))
	if v249&int32(1) != 0 {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	goto L55
L55:
	;
	F__ZN11Json_writer10end_objectEv(m, v246)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L51
	} else {
		goto L59
	}
L58:
	;
	goto L2
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	if l3&v285 != int64(0) {
		v838 = v284
		goto L1
	} else {
		goto L61
	}
L61:
	;
	goto L63
L62:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+int32(10272))), 28, 4)))
	if v778 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L63:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 10300, 4)))
	if v292 != 0 {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	goto L62
L65:
	;
	v765 = int32(m.ExcTag)
	v766 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v771 = F__ZN18Json_writer_objectD2Ev(m, v27+int32(608))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L51
	} else {
		goto L136
	}
L66:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v321*int32(296))), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 668, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 108, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	v332 = v321 - v329 + int32(1)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v332 == v333 {
		goto L80
	} else {
		goto L81
	}
L67:
	;
	v302 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 620, 1))) = uint8(v302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 608, 4))) = int32(16257352)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 616, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 612, 4))) = v306
	if v306 == v302 {
		goto L66
	} else {
		goto L72
	}
L68:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 36, 4)))
	if v293 == int32(0) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 620, 1))) = uint8(v296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 612, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 608, 4))) = int32(16257352)
	goto L66
L71:
	;
	goto L70
L72:
	;
	goto L73
L73:
	;
	F__ZN11Json_writer12start_objectEv(m, v306)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v314 = F__ZN11Json_writer10add_memberEPKc(m, v306, int32(8415121))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L65
	} else {
		goto L77
	}
L75:
	;
	goto L65
L76:
	;
	goto L74
L77:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 616, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v316, int32(8570466))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L65
	} else {
		goto L78
	}
L78:
	;
	goto L66
L79:
	;
	if l2 == v321 {
		v478 = l3
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v347 = float64(1)
	v348 = float64(0)
	goto L79
L81:
	;
	goto L82
L82:
	;
	v339 = v322 + v332*int32(296)
	v342 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(232))), 0, 8)))
	v345 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(224))), 0, 8)))
	v347 = v342
	v348 = v345
	goto L79
L83:
	;
	v499 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 8)))
	v500 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 8)))
	v501 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 8)))
	v503 = v27 + int32(312)
	v504, v504__h = 0x0, 0x0
	v505 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 160, 8))) = v505
	v507 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 112, 4))) = v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 96, 4))) = v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 80, 4))) = v507
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 64, 8))) = v505
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4))) = v507
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 8, 8))) = v505
	base.Simd_p_v128_store(m, v503, int32(16), v504, v504__h)
	base.Simd_p_v128_store(m, v503, int32(40), v504, v504__h)
	base.Simd_p_v128_store(m, v503, int32(120), v504, v504__h)
	base.Simd_p_v128_store(m, v503, int32(136), v504, v504__h)
	base.Simd_p_v128_store(m, v503, int32(272), v504, v504__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 288, 2))) = uint16(v507)
	v532 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 156, 4))) = v532
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 180, 4))) = v532
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 200, 1))) = uint8(v507)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 212, 4))) = v532
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 232, 1))) = uint8(v507)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 256, 8))) = v505
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 168, 2))) = uint16(v507)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 240, 4))) = int32(16943504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 208, 4))) = int32(16943760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 176, 4))) = int32(16943692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 152, 4))) = int32(16943616)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 244, 1))) = uint8(v507)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 248, 4))) = v507
	goto L96
L84:
	;
	v352 = (l2 - v321) & int32(3)
	if v352 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v321-l2) {
		v478 = v395
		goto L83
	} else {
		goto L92
	}
L86:
	;
	v392 = l2
	v395 = l3
	goto L85
L87:
	;
	goto L88
L88:
	;
	v358 = l2
	v361 = l3
	v362 = v352
	v367 = v322 + l2*int32(296)
	goto L89
L89:
	;
	v382 = int32(1)
	v383 = v358 - v382
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 440, 8)))
	v387 = v386 | v361
	v391 = v362 - v382
	if v391 != 0 {
		v358 = v383
		v361 = v387
		v362 = v391
		v367 = v367 - int32(296)
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v392 = v383
	v395 = v387
	goto L85
L91:
	;
	goto L90
L92:
	;
	v428 = v395
	v429 = v321 - v392
	v434 = v392*int32(296) + v322 - int32(888)
	goto L93
L93:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 440, 8)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+int32(296))), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v456 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 440, 8)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+int32(592))), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 440, 8)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+int32(888))), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 440, 8)))
	v470 = v451 | (v456 | (v461 | (v466 | v428)))
	v474 = v429 + int32(4)
	if v474 != 0 {
		v428 = v470
		v429 = v474
		v434 = v434 - int32(1184)
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v478 = v470
	goto L83
L95:
	;
	goto L94
L96:
	;
	v558 = int32(16)
	v559 = v27 + v558
	v560, v560__h = 0x0, 0x0
	v561 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 160, 8))) = v561
	v563 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 112, 4))) = v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 96, 4))) = v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 80, 4))) = v563
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 64, 8))) = v561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4))) = v563
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 8, 8))) = v561
	base.Simd_p_v128_store(m, v559, v558, v560, v560__h)
	base.Simd_p_v128_store(m, v559, int32(40), v560, v560__h)
	base.Simd_p_v128_store(m, v559, int32(120), v560, v560__h)
	base.Simd_p_v128_store(m, v559, int32(136), v560, v560__h)
	base.Simd_p_v128_store(m, v559, int32(272), v560, v560__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 288, 2))) = uint16(v563)
	v588 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 156, 4))) = v588
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 180, 4))) = v588
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 200, 1))) = uint8(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 212, 4))) = v588
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 232, 1))) = uint8(v563)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 256, 8))) = v561
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 168, 2))) = uint16(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 240, 4))) = int32(16943504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 208, 4))) = int32(16943760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 176, 4))) = int32(16943692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 152, 4))) = int32(16943616)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 244, 1))) = uint8(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 248, 4))) = v563
	goto L97
L97:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 2132, 4)))
	v617 = v27 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4))) = v29
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(10272))), 28, 4)))
	if v621 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v627 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v627, v499), v347) != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 36, 4))) = v622 + int32(1)
	goto L101
L100:
	;
	goto L101
L101:
	;
	goto L98
L102:
	;
	v631 = base.F64_mul(v347, v499)
	goto L104
L103:
	;
	v631 = v627
	goto L104
L104:
	;
	v633 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v633, v631), v500) != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v637 = base.F64_add(v500, v631)
	goto L107
L106:
	;
	v637 = v633
	goto L107
L107:
	;
	v639 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v639, v637), v348) != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v643 = base.F64_add(v348, v637)
	goto L110
L109:
	;
	v643 = v639
	goto L110
L110:
	;
	v645 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v645, v501), v347) != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v649 = base.F64_mul(v347, v501)
	goto L113
L112:
	;
	v649 = v645
	goto L113
L113:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	goto L114
L114:
	;
	v663 = v650 + v332
	v665 = v649
	v669 = v643
	goto L117
L115:
	;
	goto L64
L116:
	;
	v722 = int32(m.ExcTag)
	v723 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727+int32(10272))), 28, 4)))
	if v730 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L117:
	;
	if base.Ui32(v663) <= base.Ui32(l2) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(5)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v669
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v665
	v706 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v706
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 612, 4)))
	if v708 == int32(0) {
		goto L62
	} else {
		goto L129
	}
L119:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679+v663*int32(296))), 0, 4)))
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l1, v683, v478, v679, v663, base.B2i32(v615 == int32(0)), v665, v503, v559)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L116
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	v686 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 48, 8)))
	v688 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v688, v686), v669) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v692 = base.F64_add(v669, v686)
	goto L125
L124:
	;
	v692 = v688
	goto L125
L125:
	;
	v693 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 24, 8)))
	v695 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v695, v693), v665) != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v699 = base.F64_mul(v665, v693)
	goto L128
L127:
	;
	v699 = v695
	goto L128
L128:
	;
	v663 = v663 + int32(1)
	v665 = v699
	v669 = v692
	goto L117
L129:
	;
	v714 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v715 = F__ZN18Json_writer_object3addEPKcd(m, v27+int32(608), int32(8458825), v714)
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L116
	} else {
		goto L130
	}
L130:
	;
	v718 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	v719 = F__ZN18Json_writer_object3addEPKcd(m, v715, int32(8436255), v718)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L116
	} else {
		goto L131
	}
L131:
	;
	goto L115
L132:
	;
	{
		m.ExcTag = uint32(v722)
		m.ExcVals[0] = uint64(v723)
		m.ExcPending = 1
	}
	goto L65
L133:
	;
	goto L132
L134:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 36, 4)))
	if v733 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 36, 4))) = v733 - int32(1)
	goto L133
L136:
	;
	{
		m.ExcTag = uint32(v765)
		m.ExcVals[0] = uint64(v766)
		m.ExcPending = 1
	}
	goto L51
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 608, 4))) = int32(16257352)
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 612, 4)))
	if v790 == int32(0) {
		goto L2
	} else {
		goto L141
	}
L138:
	;
	goto L137
L139:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 36, 4)))
	if v781 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 36, 4))) = v781 - int32(1)
	goto L138
L141:
	;
	v793 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 620, 1))))
	if v793&int32(1) != 0 {
		goto L2
	} else {
		goto L142
	}
L142:
	;
	goto L143
L143:
	;
	F__ZN11Json_writer10end_objectEv(m, v790)
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L2
L145:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L51
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN26Deadlock_detection_visitor10enter_nodeEP11MDL_context(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = v5 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(base.B2i32(base.Ui32(int32(31)) < base.Ui32(v7)))
	if base.Ui32(v7) < base.Ui32(int32(32)) {
		v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		return v80
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v14 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
			v19 = l1 + int32(104)
			v20 = F___pthread_mutex_lock(m, v19)
			mBase = m.M
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = v21 + int32(1)
			v25 = F___pthread_mutex_unlock(m, v19)
			mBase = m.M
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			return v26
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v28)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 4)))
					if base.Ui32(v31+v35) < base.Ui32(v40+v42) {
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
						v48 = l1 + int32(104)
						v49 = F___pthread_mutex_lock(m, v48)
						mBase = m.M
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4))) = v50 + int32(1)
						v54 = F___pthread_mutex_unlock(m, v48)
						mBase = m.M
						if v45 == int32(0) {
						} else {
							v58 = v45 + int32(104)
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 1))))
							if v60 != 0 {
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 80, 1))) = uint8(v61)
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4)))
								if v63 != 0 {
									v75 = F_pthread_cond_signal(m, v45+int32(128))
									mBase = m.M
								} else {
								}
							} else {
								v64 = F___pthread_mutex_lock(m, v58)
								mBase = m.M
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 4)))
								v67 = v65 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 4))) = v67
								if v67 != 0 {
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 76, 4)))
									if v69 == int32(0) {
									} else {
										v75 = F_pthread_cond_signal(m, v45+int32(128))
										mBase = m.M
									}
								}
							}
							v77 = F___pthread_mutex_unlock(m, v58)
							mBase = m.M
						}
					}
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
					return v80
				}
			}
		}
	}
}
func F__ZN26Field_varstring_compressed8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 float64
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v105 float64
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
		v18 = v13
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = v17
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = int32(18519724)
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(56), v21, v21__h)
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 2))) = uint16(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v27 == int32(1) {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
		v32 = v30
	} else {
		v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
		v32 = v31
	}
	v34 = v10 + int32(52)
	v38 = F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m, l0, v34, v34, v26+v27, v32)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		v84 = int32(m.ExcTag)
		v85 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
		if v88 == int32(1) {
			v91 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v91)
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
			F_my_free(m, v93)
			mBase = m.M
			v95 = m.ExcPending
			if v95 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v103 = m.ExcPending
				if v103 != 0 {
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v84)
					m.ExcVals[0] = uint64(v85)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v84)
				m.ExcVals[0] = uint64(v85)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10447, 1))))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
		v45 = v10 + int32(16)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
		v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v41, v42, v43, v45, v45|int32(4))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			v84 = int32(m.ExcTag)
			v85 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
			if v88 == int32(1) {
				v91 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v91)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
				F_my_free(m, v93)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v84)
						m.ExcVals[0] = uint64(v85)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				{
					m.ExcTag = uint32(v84)
					m.ExcVals[0] = uint64(v85)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v52
			v55 = int32(8779917)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v55
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
			v62 = base.B2i32(v42 == v57) | base.B2i32(v59 != int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v62)
			v69 = (v40 ^ int32(1)) & int32(255) * int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 78, 2))) = uint16(v69)
			v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 78, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v71)
			F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(16), v18, v10+int32(14), v55, v41, v42, v43)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				v84 = int32(m.ExcTag)
				v85 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
				if v88 == int32(1) {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v91)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
					F_my_free(m, v93)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v84)
						m.ExcVals[0] = uint64(v85)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				v105 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
				if v106 == int32(1) {
					v109 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v109)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
					F_my_free(m, v111)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(80)
						return v105
					}
				} else {
					m.G0 = v10 + int32(80)
					return v105
				}
			}
		}
	}
}
func F__ZN26Query_compressed_log_event13get_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(165)
}
func F__ZN26Query_compressed_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752204)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752132)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v20 != 0 {
				F_my_free(m, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v31 == int32(0) {
						return l0
					} else {
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
						if v34&int32(1) == int32(0) {
							return l0
						} else {
							F_my_free(m, v31)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return l0
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v31 == int32(0) {
					return l0
				} else {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
					if v34&int32(1) == int32(0) {
						return l0
					} else {
						F_my_free(m, v31)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752132)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v20 != 0 {
			F_my_free(m, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v31 == int32(0) {
					return l0
				} else {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
					if v34&int32(1) == int32(0) {
						return l0
					} else {
						F_my_free(m, v31)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v31 == int32(0) {
				return l0
			} else {
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v34&int32(1) == int32(0) {
					return l0
				} else {
					F_my_free(m, v31)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	}
}
func F__ZN27Binlog_checkpoint_log_eventC2EPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v4 = int32(0)
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v4
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752328)
	v29 = F_my_strndup(m, l1, l2, int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v31 = int32(m.ExcTag)
		v32 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v35 = F__ZN9Log_eventD2Ev(m, l0)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
		} else {
			{
				m.ExcTag = uint32(v31)
				m.ExcVals[0] = uint64(v32)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(3)
		return l0
	}
}
func F__ZN27Create_func_binlog_gtid_pos12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v6 = int32(0)
	F_my_error(m, int32(1381), v6, v6)
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN27Field_iterator_natural_join11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
		v9 = F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m, l1, v6, v5, v5+int32(4))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		return v14
	}
}
func F__ZN27Warnings_only_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l2 == int32(1064) {
		v57 = int32(1)
	} else {
		if l2 == int32(1454) {
			v57 = int32(1)
		} else {
			if l2 == int32(1603) {
				v57 = int32(1)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				if v20 != int32(2) {
					v57 = int32(0)
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 556, 4)))
					if v24 == int32(5) {
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 556, 4)))
						if v32 != int32(6) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = l2
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v36
							v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v38)
							v40 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 5, 1))) = uint8(v40)
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(12))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v42
							v47 = F_strmake(m, v23+int32(18), l5, int32(511))
							mBase = m.M
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 688, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 556, 4))) = int32(5)
						} else {
						}
					}
					v57 = int32(1)
				}
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v57
}
func F__ZN28Column_definition_attributes18set_length_and_decERK21Lex_length_and_dec_st(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
	if v4&int32(8) != 0 {
		v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		if v4&int32(32) != 0 {
			v11 = int64(4294967296)
		} else {
			v11 = v8
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v11
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v14 = v13
	} else {
		v14 = v4
	}
	if v14&int32(16) != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v17)
	} else {
	}
	return
}
func F__ZN28Create_func_natural_sort_key12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(128))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v39 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16534900)
		} else {
		}
		return v7
	}
}
func F__ZN28Format_description_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	return int32(229)
}
func F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v76 int64
	_ = v76
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	v3 = int64(0)
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v3
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 122, 1))) = uint8(v30)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v30)
	v34 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v34)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752932)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))) = uint16(v30)
	v45 = int32(172)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))) = uint8(v45)
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27400560, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 114, 2))) = uint16(v48)
	v63 = int32(66)
	base.Simd_p_fx824(m, l0)
	v67 = F__ZN28Format_description_log_event20master_version_splitC2EPKc(m, v8, l0+v63)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		return int32(0)
	} else {
		v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v71
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1275641856)
		v76 = int64(base.Ui64(v71) >> (uint(int64(32)) % 64))
		if v71&int64(65535) != int64(0) {
			if v76 != int64(0) {
				v89 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v89)
				v91 = int32(1290)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 2))) = uint16(v91)
				v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))))
				v94 = int32(8)
				v100 = (v93<<(uint(v94)%32) | int32(base.Ui32(v93)>>(uint(v94)%32))) & int32(65535)
				if v100 != int32(2565) {
					if base.Ui32(v100) < base.Ui32(int32(2565)) {
						v107 = int32(-1)
					} else {
						v107 = int32(1)
					}
					v115 = v107
				} else {
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(122))), 0, 1))))
					v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(15))), 0, 1))))
					v115 = v110 - v113
				}
				if v115 < int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1544077312)
					if v71&int64(255) != int64(10) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
					} else {
						v126 = base.I32_wrap_i64(int64(base.Ui64(v71) >> (uint(int64(8)) % 64)))
						if base.Ui32(int32(9)) < base.Ui32(v126&int32(255)) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
						} else {
							v133 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126&int32(15))), 16750568, 1))))
							if int32(base.Ui32(base.I32_wrap_i64(v71))>>(uint(int32(16))%32))&int32(255) < v133 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
							}
						}
					}
				}
			} else {
			}
		} else {
			if v71&int64(16711680) == int64(0) {
			} else {
				if v76 == int64(0) {
				} else {
					v89 = int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v89)
					v91 = int32(1290)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 2))) = uint16(v91)
					v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))))
					v94 = int32(8)
					v100 = (v93<<(uint(v94)%32) | int32(base.Ui32(v93)>>(uint(v94)%32))) & int32(65535)
					if v100 != int32(2565) {
						if base.Ui32(v100) < base.Ui32(int32(2565)) {
							v107 = int32(-1)
						} else {
							v107 = int32(1)
						}
						v115 = v107
					} else {
						v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(122))), 0, 1))))
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(15))), 0, 1))))
						v115 = v110 - v113
					}
					if v115 < int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1544077312)
						if v71&int64(255) != int64(10) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
						} else {
							v126 = base.I32_wrap_i64(int64(base.Ui64(v71) >> (uint(int64(8)) % 64)))
							if base.Ui32(int32(9)) < base.Ui32(v126&int32(255)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
							} else {
								v133 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126&int32(15))), 16750568, 1))))
								if int32(base.Ui32(base.I32_wrap_i64(v71))>>(uint(int32(16))%32))&int32(255) < v133 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1560854528)
								}
							}
						}
					}
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
		m.G0 = v8 + int32(16)
		return l0
	}
}
func F__ZN29Create_func_json_array_insert13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
		v21 = int32(0)
		F_my_error(m, int32(1582), v21, v9)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v65 = v21
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
			m.G0 = v9 + int32(16)
			return v65
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v13 < int32(3) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
			v21 = int32(0)
			F_my_error(m, int32(1582), v21, v9)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v65 = v21
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
				m.G0 = v9 + int32(16)
				return v65
			}
		} else {
			if v13&int32(1) != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v30 = F_alloc_root(m, v28, int32(360))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v30 == int32(0) {
						v65 = int32(0)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
						m.G0 = v9 + int32(16)
						return v65
					} else {
						v41 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v30, l1, l3)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4))) = v43
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4))) = v45
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 128, 8))) = int64(0)
							v49 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))) = uint16(v49)
							v51, v51__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v41, int32(176), v51, v51__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 2))) = uint16(v45)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 196, 4))) = v43
							base.Simd_p_v128_store(m, v41, int32(200), v6, v6__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 216, 2))) = uint16(v45)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16724688)
							v65 = v41
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
							m.G0 = v9 + int32(16)
							return v65
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
				v21 = int32(0)
				F_my_error(m, int32(1582), v21, v9)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v65 = v21
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
					m.G0 = v9 + int32(16)
					return v65
				}
			}
		}
	}
}
func F__ZN29Single_line_formatting_helper17disable_and_flushEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v14 != int32(3) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	v20 = l0 + int32(4)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if base.Ui32(v21) <= base.Ui32(v20) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v12 + int32(16)
	return
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v20
	goto L3
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v24 = F_strlen(m, v20)
	mBase = m.M
	v25 = F__ZN11Json_writer10add_memberEPKcm(m, v23, v20, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	if v14 != int32(2) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v71 = v24 + v20 + int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if base.Ui32(v72) <= base.Ui32(v71) {
		goto L4
	} else {
		goto L22
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	switch v30 - int32(1) {
	case 0:
		goto L12
	default:
		goto L11
	case 2:
		goto L10
	}
L10:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 5, 1))))
	if v37 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = int32(0)
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = int32(2)
	goto L8
L13:
	;
	F__ZN11Json_writer13start_elementEv(m, v29)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 128, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 4)))
	if base.Ui32(v43+int32(1)) <= base.Ui32(v42) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L15
L17:
	;
	v60 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))) = uint8(v60)
	v62 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v62)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v64 + int32(2)
	goto L8
L18:
	;
	v47 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v47)
	v54 = F__ZN6String6appendEPKcm(m, v29+int32(104), v12+int32(13), int32(1))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4))) = v56 + int32(1)
	goto L17
L21:
	;
	goto L17
L22:
	;
	v79 = v71
	goto L23
L23:
	;
	v83 = F_strlen(m, v79)
	mBase = m.M
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	if v85 != int32(2) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L4
L25:
	;
	v326 = v83 + v79 + int32(1)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if base.Ui32(v326) < base.Ui32(v327) {
		v79 = v326
		goto L23
	} else {
		goto L91
	}
L26:
	;
	F__ZN29Single_line_formatting_helper17disable_and_flushEv(m, v84+int32(8))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L6
	} else {
		goto L67
	}
L27:
	;
	v88 = int32(0)
	if v79&int32(3) == v88 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if v235 != 0 {
		goto L26
	} else {
		goto L62
	}
L29:
	;
	v235 = int32(0)
	goto L28
L30:
	;
	v213 = v205
	v214 = v206
	goto L56
L31:
	;
	if v160 == int32(0) {
		goto L29
	} else {
		goto L47
	}
L32:
	;
	v158 = v79
	v159 = v83
	v160 = base.B2i32(v83 != v88)
	goto L31
L33:
	;
	if v83 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v100 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v205 = v79
	v206 = v83
	goto L30
L36:
	;
	goto L37
L37:
	;
	v104 = int32(1)
	v105 = v83 - v104
	v106 = int32(0)
	v107 = base.B2i32(v105 != v106)
	v109 = v79 + v104
	if v109&int32(3) == v106 {
		v158 = v109
		v159 = v105
		v160 = v107
		goto L31
	} else {
		goto L38
	}
L38:
	;
	if v105 == int32(0) {
		v158 = v109
		v159 = v105
		v160 = v107
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v116 == int32(0) {
		v205 = v109
		v206 = v105
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v120 = int32(2)
	v121 = v83 - v120
	v122 = int32(0)
	v123 = base.B2i32(v121 != v122)
	v125 = v79 + v120
	if v125&int32(3) == v122 {
		v158 = v125
		v159 = v121
		v160 = v123
		goto L31
	} else {
		goto L41
	}
L41:
	;
	if v121 == int32(0) {
		v158 = v125
		v159 = v121
		v160 = v123
		goto L31
	} else {
		goto L42
	}
L42:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v132 == int32(0) {
		v205 = v125
		v206 = v121
		goto L30
	} else {
		goto L43
	}
L43:
	;
	v136 = int32(3)
	v137 = v83 - v136
	v138 = int32(0)
	v139 = base.B2i32(v137 != v138)
	v141 = v79 + v136
	if v141&v136 == v138 {
		v158 = v141
		v159 = v137
		v160 = v139
		goto L31
	} else {
		goto L44
	}
L44:
	;
	if v137 == int32(0) {
		v158 = v141
		v159 = v137
		v160 = v139
		goto L31
	} else {
		goto L45
	}
L45:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if v148 == int32(0) {
		v205 = v141
		v206 = v137
		goto L30
	} else {
		goto L46
	}
L46:
	;
	v152 = int32(4)
	v155 = v83 - v152
	v158 = v79 + v152
	v159 = v155
	v160 = base.B2i32(v155 != int32(0))
	goto L31
L47:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v163 == int32(0) {
		v197 = v158
		v198 = v159
		goto L48
	} else {
		goto L49
	}
L48:
	;
	if v198 == int32(0) {
		goto L29
	} else {
		goto L55
	}
L49:
	;
	if base.Ui32(v159) < base.Ui32(int32(4)) {
		v197 = v158
		v198 = v159
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v176 = v158
	v177 = v159
	goto L51
L51:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v181 = v180 ^ int32(0)
	v184 = int32(-2139062144)
	if (int32(16843008)-v181|v181)&v184 != v184 {
		v205 = v176
		v206 = v177
		goto L30
	} else {
		goto L53
	}
L52:
	;
	v197 = v189
	v198 = v191
	goto L48
L53:
	;
	v188 = int32(4)
	v189 = v176 + v188
	v191 = v177 - v188
	if base.Ui32(int32(3)) < base.Ui32(v191) {
		v176 = v189
		v177 = v191
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v205 = v197
	v206 = v198
	goto L30
L56:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	if int32(0) == v216 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L29
L58:
	;
	v235 = v213
	goto L28
L59:
	;
	goto L60
L60:
	;
	v218 = int32(1)
	v221 = v214 - v218
	if v221 != 0 {
		v213 = v213 + v218
		v214 = v221
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4)))
	if base.Ui32(v83+v236-int32(77)) < base.Ui32(int32(-81)) {
		goto L26
	} else {
		goto L63
	}
L63:
	;
	if v83 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 92, 4)))
	base.MemoryCopy(m, v242, v79, v83)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 92, 4)))
	v245 = v244 + v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 92, 4))) = v245 + int32(1)
	v249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v249)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4))) = v83 + v251 + int32(4)
	goto L25
L67:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 5, 1))))
	if v260 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	F__ZN11Json_writer13start_elementEv(m, v84)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L6
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v266 = v84 + int32(104)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 128, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 4)))
	if base.Ui32(v267) < base.Ui32(v268+int32(1)) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L70
L72:
	;
	if base.Ui32(v83+v285) <= base.Ui32(v286) {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4))) = v272 + int32(1)
	v285 = v268
	v286 = v267
	goto L72
L74:
	;
	goto L75
L75:
	;
	v276 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v276)
	v281 = F__ZN6String6appendEPKcm(m, v266, v12+int32(15), int32(1))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L6
	} else {
		goto L76
	}
L76:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 128, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 4)))
	v285 = v284
	v286 = v283
	goto L72
L77:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 128, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 4)))
	if base.Ui32(v303) < base.Ui32(v304+int32(1)) {
		goto L87
	} else {
		goto L88
	}
L78:
	;
	v289 = F__ZN6String6appendEPKcm(m, v266, v79, v83)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L6
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	if base.Ui32(v285) < base.Ui32(v286) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L77
L82:
	;
	v292 = v286 - v285
	v293 = F__ZN6String6appendEPKcm(m, v266, v79, v292)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L6
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4))) = v299 + v83
	goto L77
L85:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4))) = v295 + (v83 - v292)
	goto L77
L86:
	;
	v319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 5, 1))) = uint8(v319)
	goto L25
L87:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 132, 4))) = v308 + int32(1)
	goto L86
L88:
	;
	goto L89
L89:
	;
	v312 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))) = uint8(v312)
	v317 = F__ZN6String6appendEPKcm(m, v266, v12+int32(14), int32(1))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L6
	} else {
		goto L90
	}
L90:
	;
	goto L86
L91:
	;
	goto L24
}
func F__ZN29Sys_var_charset_collation_map14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2644, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v10 = v8
	} else {
		v10 = int32(27401456)
	}
	base.MemoryCopy(m, l1+int32(2576), v10, int32(68))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2644, 4))) = v4 + int32(1)
	return int32(0)
}
func F__ZN29select_materialize_with_stats19create_result_tableEP3THDP4ListI4ItemEbyPK25st_mysql_const_lex_stringbbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	v7 = l6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v11
	v15 = int32(1)
	v23 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, l1, l0+int32(48), l2, int32(0), l3, v15, l4, int64(-1), l5, l7^v15, l8)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v23
		if v23 == int32(0) {
			v70 = v15
			return v70
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 588, 4)))
			v36 = F_alloc_root(m, v31, v33*int32(24))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v36
				if v36 == int32(0) {
					v70 = v15
					return v70
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 588, 4)))
					v46 = v44 * int32(24)
					if v46 != 0 {
						base.MemoryFill(m, v36, int32(0), v46)
					} else {
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(0)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 340, 4)))
					v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v54, int32(14))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 340, 4)))
						v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, int32(25))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v70 = int32(0)
							return v70
						}
					}
				}
			}
		}
	}
}
func F__ZN2ib6loggerlsIbEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
