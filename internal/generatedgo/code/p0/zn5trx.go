package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5trx_t10mutex_lockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	v6 = l0 + int32(88)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	if v13&int32(15) == int32(0) {
		v19 = int32(10)
		v21 = base.AtomicRmwCmpxchg32(m, v6, int32(4), int32(0), v19)
		v154 = v21 & v19
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v27 = v25 & int32(1073741823)
		v28 = m.G1
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
		if v27 != v32 {
			v57 = int32(56)
			if v27 == int32(1073741822) {
				v141 = v57
				v147 = v141
			} else {
				if v27 == int32(0) {
					if v25 == int32(0) {
						if v24&int32(128) != 0 {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
							if v69 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
							} else {
							}
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
							if v74 != 0 {
								v80 = v32 | int32(-2147483648)
							} else {
								v80 = v32
							}
							v82 = v80
						} else {
							v82 = v32
						}
						v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
						if v25 != v87 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
							v91 = int32(12)
							if v24&v91 == v91 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
								if v95 != 0 {
									v141 = v57
									v147 = v141
								} else {
									v147 = int32(10)
								}
							} else {
								v147 = int32(10)
							}
						} else {
							if v24&int32(8) == int32(0) {
								v114 = v25
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
								v120 = v31 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
								v123 = l0 + int32(104)
								if v117 != v120 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
								v129 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
								if v114 == v129 {
									v141 = v129
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
									v141 = int32(62)
								}
								v147 = v141
							} else {
								v101 = v25
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
								if v104 == int32(0) {
									v114 = v101
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
									v120 = v31 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
									v123 = l0 + int32(104)
									if v117 != v120 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
									v129 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
									if v114 == v129 {
										v141 = v129
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
										v141 = int32(62)
									}
									v147 = v141
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
									if v24&int32(4) != 0 {
										v113 = int32(56)
									} else {
										v113 = int32(10)
									}
									v147 = v113
								}
							}
						}
					} else {
						if v24&int32(4) != 0 {
							if v24&int32(128) != 0 {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
								if v69 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
								} else {
								}
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
								if v74 != 0 {
									v80 = v32 | int32(-2147483648)
								} else {
									v80 = v32
								}
								v82 = v80
							} else {
								v82 = v32
							}
							v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
							if v25 != v87 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
								v91 = int32(12)
								if v24&v91 == v91 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
									if v95 != 0 {
										v141 = v57
										v147 = v141
									} else {
										v147 = int32(10)
									}
								} else {
									v147 = int32(10)
								}
							} else {
								if v24&int32(8) == int32(0) {
									v114 = v25
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
									v120 = v31 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
									v123 = l0 + int32(104)
									if v117 != v120 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
									v129 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
									if v114 == v129 {
										v141 = v129
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
										v141 = int32(62)
									}
									v147 = v141
								} else {
									v101 = v25
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
									if v104 == int32(0) {
										v114 = v101
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
										v120 = v31 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
										v123 = l0 + int32(104)
										if v117 != v120 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
										v129 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
										if v114 == v129 {
											v141 = v129
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
											v141 = int32(62)
										}
										v147 = v141
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
										if v24&int32(4) != 0 {
											v113 = int32(56)
										} else {
											v113 = int32(10)
										}
										v147 = v113
									}
								}
							}
						} else {
							v147 = int32(10)
						}
					}
				} else {
					v147 = int32(10)
				}
			}
		} else {
			if v24&int32(8) == int32(0) {
				if v24&int32(3) != int32(1) {
					v57 = int32(56)
					if v27 == int32(1073741822) {
						v141 = v57
						v147 = v141
					} else {
						if v27 == int32(0) {
							if v25 == int32(0) {
								if v24&int32(128) != 0 {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
									if v69 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
									} else {
									}
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
									if v74 != 0 {
										v80 = v32 | int32(-2147483648)
									} else {
										v80 = v32
									}
									v82 = v80
								} else {
									v82 = v32
								}
								v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
								if v25 != v87 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
									v91 = int32(12)
									if v24&v91 == v91 {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
										if v95 != 0 {
											v141 = v57
											v147 = v141
										} else {
											v147 = int32(10)
										}
									} else {
										v147 = int32(10)
									}
								} else {
									if v24&int32(8) == int32(0) {
										v114 = v25
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
										v120 = v31 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
										v123 = l0 + int32(104)
										if v117 != v120 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
										v129 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
										if v114 == v129 {
											v141 = v129
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
											v141 = int32(62)
										}
										v147 = v141
									} else {
										v101 = v25
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
										if v104 == int32(0) {
											v114 = v101
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
											v120 = v31 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
											v123 = l0 + int32(104)
											if v117 != v120 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
											v129 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
											if v114 == v129 {
												v141 = v129
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
												v141 = int32(62)
											}
											v147 = v141
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
											if v24&int32(4) != 0 {
												v113 = int32(56)
											} else {
												v113 = int32(10)
											}
											v147 = v113
										}
									}
								}
							} else {
								if v24&int32(4) != 0 {
									if v24&int32(128) != 0 {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
										if v69 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
										} else {
										}
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
										if v74 != 0 {
											v80 = v32 | int32(-2147483648)
										} else {
											v80 = v32
										}
										v82 = v80
									} else {
										v82 = v32
									}
									v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
									if v25 != v87 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
										v91 = int32(12)
										if v24&v91 == v91 {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
											if v95 != 0 {
												v141 = v57
												v147 = v141
											} else {
												v147 = int32(10)
											}
										} else {
											v147 = int32(10)
										}
									} else {
										if v24&int32(8) == int32(0) {
											v114 = v25
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
											v120 = v31 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
											v123 = l0 + int32(104)
											if v117 != v120 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
											v129 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
											if v114 == v129 {
												v141 = v129
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
												v141 = int32(62)
											}
											v147 = v141
										} else {
											v101 = v25
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
											if v104 == int32(0) {
												v114 = v101
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
												v120 = v31 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
												v123 = l0 + int32(104)
												if v117 != v120 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
												v129 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
												if v114 == v129 {
													v141 = v129
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
													v141 = int32(62)
												}
												v147 = v141
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
												if v24&int32(4) != 0 {
													v113 = int32(56)
												} else {
													v113 = int32(10)
												}
												v147 = v113
											}
										}
									}
								} else {
									v147 = int32(10)
								}
							}
						} else {
							v147 = int32(10)
						}
					}
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v50) {
						v141 = int32(6)
						v147 = v141
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v50 + int32(1)
						v147 = int32(0)
					}
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
				if int32(0) <= v38 {
					if v24&int32(3) != int32(1) {
						v57 = int32(56)
						if v27 == int32(1073741822) {
							v141 = v57
							v147 = v141
						} else {
							if v27 == int32(0) {
								if v25 == int32(0) {
									if v24&int32(128) != 0 {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
										if v69 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
										} else {
										}
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
										if v74 != 0 {
											v80 = v32 | int32(-2147483648)
										} else {
											v80 = v32
										}
										v82 = v80
									} else {
										v82 = v32
									}
									v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
									if v25 != v87 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
										v91 = int32(12)
										if v24&v91 == v91 {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
											if v95 != 0 {
												v141 = v57
												v147 = v141
											} else {
												v147 = int32(10)
											}
										} else {
											v147 = int32(10)
										}
									} else {
										if v24&int32(8) == int32(0) {
											v114 = v25
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
											v120 = v31 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
											v123 = l0 + int32(104)
											if v117 != v120 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
											v129 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
											if v114 == v129 {
												v141 = v129
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
												v141 = int32(62)
											}
											v147 = v141
										} else {
											v101 = v25
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
											if v104 == int32(0) {
												v114 = v101
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
												v120 = v31 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
												v123 = l0 + int32(104)
												if v117 != v120 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
												v129 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
												if v114 == v129 {
													v141 = v129
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
													v141 = int32(62)
												}
												v147 = v141
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
												if v24&int32(4) != 0 {
													v113 = int32(56)
												} else {
													v113 = int32(10)
												}
												v147 = v113
											}
										}
									}
								} else {
									if v24&int32(4) != 0 {
										if v24&int32(128) != 0 {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
											if v69 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4))) = int32(-12)
											} else {
											}
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = l0 + int32(104)
											if v74 != 0 {
												v80 = v32 | int32(-2147483648)
											} else {
												v80 = v32
											}
											v82 = v80
										} else {
											v82 = v32
										}
										v87 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v25, v82|v25&int32(1073741824))
										if v25 != v87 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
											v91 = int32(12)
											if v24&v91 == v91 {
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
												if v95 != 0 {
													v141 = v57
													v147 = v141
												} else {
													v147 = int32(10)
												}
											} else {
												v147 = int32(10)
											}
										} else {
											if v24&int32(8) == int32(0) {
												v114 = v25
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
												v120 = v31 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
												v123 = l0 + int32(104)
												if v117 != v120 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
												v129 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
												if v114 == v129 {
													v141 = v129
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
													v141 = int32(62)
												}
												v147 = v141
											} else {
												v101 = v25
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
												if v104 == int32(0) {
													v114 = v101
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
													v120 = v31 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
													v123 = l0 + int32(104)
													if v117 != v120 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
													v129 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
													if v114 == v129 {
														v141 = v129
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
														v141 = int32(62)
													}
													v147 = v141
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
													if v24&int32(4) != 0 {
														v113 = int32(56)
													} else {
														v113 = int32(10)
													}
													v147 = v113
												}
											}
										}
									} else {
										v147 = int32(10)
									}
								}
							} else {
								v147 = int32(10)
							}
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v50) {
							v141 = int32(6)
							v147 = v141
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v50 + int32(1)
							v147 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
					v101 = v25 & int32(1073741824)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
					if v104 == int32(0) {
						v114 = v101
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v117
						v120 = v31 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v120
						v123 = l0 + int32(104)
						if v117 != v120 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117-int32(4))), 0, 4))) = v123
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4))) = v123
						v129 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v129
						if v114 == v129 {
							v141 = v129
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
							v141 = int32(62)
						}
						v147 = v141
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(0)
						if v24&int32(4) != 0 {
							v113 = int32(56)
						} else {
							v113 = int32(10)
						}
						v147 = v113
					}
				}
			}
		}
		v154 = v147
	}
	if v154 != 0 {
		F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v6)
		mBase = m.M
		v159 = m.ExcPending
		if v159 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN5trx_t13release_locksEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v593 int32
	_ = v593
	var v600 int32
	_ = v600
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v766 int32
	_ = v766
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v881 int32
	_ = v881
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v928 int32
	_ = v928
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v867
	v871 = base.AtomicRmwXchg32(m, l0, int32(64), int32(0))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if v874 != 0 {
		goto L288
	} else {
		goto L289
	}
L2:
	;
	v17 = l0 + int32(88)
	v26 = int32(5)
	goto L4
L3:
	;
	v783 = base.AtomicLoad32_8u(m, int32(27585616), int32(0))
	if v783 == int32(1) {
		goto L269
	} else {
		goto L270
	}
L4:
	;
	v31 = v26 - int32(1)
	goto L6
L5:
	;
	goto L170
L6:
	;
	goto L8
L7:
	;
	if v478 != 0 {
		goto L3
	} else {
		goto L168
	}
L8:
	;
	v43 = int32(27585408)
	goto L14
L9:
	;
	if v64 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	goto L9
L12:
	;
	v64 = v62
	goto L11
L13:
	;
	v62 = int32(10)
	goto L12
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v50&int32(2147483647) - int32(2147483646) {
	case 0:
		v62 = int32(6)
		goto L12
	case 1:
		goto L13
	default:
		goto L16
	}
L15:
	;
	v64 = int32(0)
	goto L11
L16:
	;
	v58 = base.AtomicRmwCmpxchg32(m, v43, int32(0), v50, v50+int32(1))
	if v58 != v50 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27585408))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	goto L23
L21:
	;
	return
L22:
	;
	goto L20
L23:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v77&int32(15) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	if v218 != 0 {
		goto L73
	} else {
		goto L74
	}
L26:
	;
	goto L24
L27:
	;
	v83 = int32(10)
	v85 = base.AtomicRmwCmpxchg32(m, v17, int32(4), int32(0), v83)
	v218 = v85 & v83
	goto L26
L28:
	;
	goto L29
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v91 = v89 & int32(1073741823)
	v92 = m.G1
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4)))
	if v91 != v96 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v218 = v211
	goto L26
L31:
	;
	v211 = v205
	goto L30
L32:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v181
	v184 = v95 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v184
	v187 = l0 + int32(104)
	if v181 != v184 {
		goto L69
	} else {
		goto L70
	}
L33:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v168 == int32(0) {
		v178 = v165
		goto L32
	} else {
		goto L65
	}
L34:
	;
	v121 = int32(56)
	if v91 == int32(1073741822) {
		v205 = v121
		goto L31
	} else {
		goto L41
	}
L35:
	;
	if v88&int32(8) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v88&int32(3) != int32(1) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if int32(0) <= v102 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(0)
	v165 = v89 & int32(1073741824)
	goto L33
L39:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v114) {
		v205 = int32(6)
		goto L31
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v114 + int32(1)
	v211 = int32(0)
	goto L30
L41:
	;
	if v91 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v88&int32(128) != 0 {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	if v89 == int32(0) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v211 = int32(10)
	goto L30
L46:
	;
	if v88&int32(4) != 0 {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 76, 4)))
	if v133 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v146 = v96
	goto L50
L50:
	;
	v151 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v89, v146|v89&int32(1073741824))
	if v89 != v151 {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 76, 4))) = int32(-12)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = l0 + int32(104)
	if v138 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v144 = v96 | int32(-2147483648)
	goto L56
L55:
	;
	v144 = v96
	goto L56
L56:
	;
	v146 = v144
	goto L50
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = int32(0)
	v155 = int32(12)
	if v88&v155 == v155 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	if v88&int32(8) == int32(0) {
		v178 = v89
		goto L32
	} else {
		goto L64
	}
L60:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v159 != 0 {
		v205 = v121
		goto L31
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v211 = int32(10)
	goto L30
L63:
	;
	goto L62
L64:
	;
	v165 = v89
	goto L33
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = int32(0)
	if v88&int32(4) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v177 = int32(56)
	goto L68
L67:
	;
	v177 = int32(10)
	goto L68
L68:
	;
	v211 = v177
	goto L30
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181-int32(4))), 0, 4))) = v187
	goto L71
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 72, 4))) = v187
	v193 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = v193
	if v178 == v193 {
		v205 = v193
		goto L31
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(0)
	v205 = int32(62)
	goto L31
L73:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v17)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L21
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	v230 = v224
	v231 = int32(1)
	v236 = int32(-1000)
	goto L77
L76:
	;
	goto L75
L77:
	;
	if v230 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L148
L79:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4)))
	if v239&int32(8) == int32(0) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v478 = v231
	goto L81
L81:
	;
	goto L78
L82:
	;
	v475 = v236 + int32(1)
	if v475 != 0 {
		v230 = v470
		v231 = v471
		v236 = v475
		goto L77
	} else {
		goto L147
	}
L83:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	v470 = v467
	v471 = int32(1)
	goto L82
L84:
	;
	if v239&int32(24576) != 0 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	v416 = F__ZN12dict_table_t23lock_mutex_trylock_spinEv(m, v415)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L21
	} else {
		goto L125
	}
L87:
	;
	if v239&int32(8192) != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v252 = int32(168)
	goto L89
L89:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 27585348, 4)))
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 8)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 27585344, 4)))
	v263 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v254)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v254), v262)
	v264 = int32(2)
	v268 = base.I32_div_u_s(v263, int32(15))
	v275 = (v253 + v263<<(uint(v264)%32) + v268<<(uint(v264)%32) + int32(4)) & int32(-64)
	v276 = int32(0)
	v277 = int32(1)
	v281 = base.AtomicRmwCmpxchg32(m, v275, v276, v276, int32(-2147483648))
	if v281 == v276 {
		v374 = v277
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v251 = int32(176)
	goto L92
L91:
	;
	v251 = int32(184)
	goto L92
L92:
	;
	v252 = v251
	goto L89
L93:
	;
	if v374 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L94:
	;
	goto L93
L95:
	;
	v284 = int32(0)
	v287 = base.AtomicRmwCmpxchg32(m, v275, v284, v284, int32(-2147483648))
	if v287 == v284 {
		v374 = v277
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v290 = int32(0)
	v293 = base.AtomicRmwCmpxchg32(m, v275, v290, v290, int32(-2147483648))
	if v293 == v290 {
		v374 = v277
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v296 = int32(0)
	v299 = base.AtomicRmwCmpxchg32(m, v275, v296, v296, int32(-2147483648))
	if v299 == v296 {
		v374 = v277
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v302 = int32(0)
	v305 = base.AtomicRmwCmpxchg32(m, v275, v302, v302, int32(-2147483648))
	if v305 == v302 {
		v374 = v277
		goto L94
	} else {
		goto L99
	}
L99:
	;
	v308 = int32(0)
	v311 = base.AtomicRmwCmpxchg32(m, v275, v308, v308, int32(-2147483648))
	if v311 == v308 {
		v374 = v277
		goto L94
	} else {
		goto L100
	}
L100:
	;
	v314 = int32(0)
	v317 = base.AtomicRmwCmpxchg32(m, v275, v314, v314, int32(-2147483648))
	if v317 == v314 {
		v374 = v277
		goto L94
	} else {
		goto L101
	}
L101:
	;
	v320 = int32(0)
	v323 = base.AtomicRmwCmpxchg32(m, v275, v320, v320, int32(-2147483648))
	if v323 == v320 {
		v374 = v277
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v326 = int32(0)
	v329 = base.AtomicRmwCmpxchg32(m, v275, v326, v326, int32(-2147483648))
	if v329 == v326 {
		v374 = v277
		goto L94
	} else {
		goto L103
	}
L103:
	;
	v332 = int32(0)
	v335 = base.AtomicRmwCmpxchg32(m, v275, v332, v332, int32(-2147483648))
	if v335 == v332 {
		v374 = v277
		goto L94
	} else {
		goto L104
	}
L104:
	;
	v338 = int32(0)
	v341 = base.AtomicRmwCmpxchg32(m, v275, v338, v338, int32(-2147483648))
	if v341 == v338 {
		v374 = v277
		goto L94
	} else {
		goto L105
	}
L105:
	;
	v344 = int32(0)
	v347 = base.AtomicRmwCmpxchg32(m, v275, v344, v344, int32(-2147483648))
	if v347 == v344 {
		v374 = v277
		goto L94
	} else {
		goto L106
	}
L106:
	;
	v350 = int32(0)
	v353 = base.AtomicRmwCmpxchg32(m, v275, v350, v350, int32(-2147483648))
	if v353 == v350 {
		v374 = v277
		goto L94
	} else {
		goto L107
	}
L107:
	;
	v356 = int32(0)
	v359 = base.AtomicRmwCmpxchg32(m, v275, v356, v356, int32(-2147483648))
	if v359 == v356 {
		v374 = v277
		goto L94
	} else {
		goto L108
	}
L108:
	;
	v362 = int32(0)
	v365 = base.AtomicRmwCmpxchg32(m, v275, v362, v362, int32(-2147483648))
	if v365 == v362 {
		v374 = v277
		goto L94
	} else {
		goto L109
	}
L109:
	;
	v368 = int32(0)
	v371 = base.AtomicRmwCmpxchg32(m, v275, v368, v368, int32(-2147483648))
	v374 = base.B2i32(v371 == v368)
	goto L94
L110:
	;
	v470 = v238
	v471 = int32(0)
	goto L82
L111:
	;
	goto L112
L112:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v230, int32(0))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L21
	} else {
		goto L113
	}
L113:
	;
	v382 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v384 = int32(0)
	v385 = base.AtomicRmwSub32(m, v275, v384, int32(-2147483648))
	v386 = int32(27585464)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v388 == v384 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v413 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	if v231 != 0 {
		goto L83
	} else {
		goto L124
	}
L115:
	;
	v392 = F___private_cond_signal(m, v386, int32(1))
	mBase = m.M
	goto L114
L116:
	;
	goto L117
L117:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
	if v393 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v395 = int32(27585472)
	goto L121
L119:
	;
	goto L120
L120:
	;
	goto L114
L121:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
	v402 = base.AtomicRmwCmpxchg32(m, v395, int32(0), v398, v398+int32(1))
	if v398 != v402 {
		goto L121
	} else {
		goto L123
	}
L122:
	;
	F___wasilibc_futex_wake_wasix(m, v395, int32(1))
	mBase = m.M
	goto L120
L123:
	;
	goto L122
L124:
	;
	v470 = v238
	v471 = int32(0)
	goto L82
L125:
	;
	if v416 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v470 = v238
	v471 = int32(0)
	goto L82
L127:
	;
	goto L128
L128:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, v230, int32(0))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L21
	} else {
		goto L129
	}
L129:
	;
	goto L130
L130:
	;
	v425 = v415 + int32(280)
	goto L134
L131:
	;
	v461 = int32(0)
	if v231 == v461 {
		v470 = v238
		v471 = v461
		goto L82
	} else {
		goto L146
	}
L133:
	;
	goto L131
L134:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v437 = int32(1)
	v441 = v436 & int32(2147483647)
	if v441 != v437 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v448 != 0 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	v444 = v436 - v437
	goto L138
L137:
	;
	v444 = int32(0)
	goto L138
L138:
	;
	if v441 != int32(2147483647) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v448 = v444
	goto L141
L140:
	;
	v448 = int32(0)
	goto L141
L141:
	;
	v450 = base.AtomicRmwCmpxchg32(m, v425, int32(0), v436, v448)
	if v450 != v436 {
		goto L134
	} else {
		goto L142
	}
L142:
	;
	goto L135
L143:
	;
	goto L133
L144:
	;
	v452 = int32(0)
	if base.B2i32(v435 == v452)&base.B2i32(v452 <= v436) != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F___wasilibc_futex_wake_wasix(m, v425, v441)
	mBase = m.M
	goto L143
L146:
	;
	goto L83
L147:
	;
	v478 = v471
	goto L81
L148:
	;
	v482 = int32(27585408)
	goto L152
L149:
	;
	goto L164
L151:
	;
	goto L149
L152:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v494 = int32(1)
	v498 = v493 & int32(2147483647)
	if v498 != v494 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	if v505 != 0 {
		goto L161
	} else {
		goto L162
	}
L154:
	;
	v501 = v493 - v494
	goto L156
L155:
	;
	v501 = int32(0)
	goto L156
L156:
	;
	if v498 != int32(2147483647) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v505 = v501
	goto L159
L158:
	;
	v505 = int32(0)
	goto L159
L159:
	;
	v507 = base.AtomicRmwCmpxchg32(m, v482, int32(0), v493, v505)
	if v507 != v493 {
		goto L152
	} else {
		goto L160
	}
L160:
	;
	goto L153
L161:
	;
	goto L151
L162:
	;
	v509 = int32(0)
	if base.B2i32(v492 == v509)&base.B2i32(v509 <= v493) != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	F___wasilibc_futex_wake_wasix(m, v482, v498)
	mBase = m.M
	goto L161
L164:
	;
	v518 = F___pthread_mutex_unlock(m, v17)
	mBase = m.M
	goto L165
L165:
	;
	if base.B2i32(v230 != int32(0))&v478 != 0 {
		goto L6
	} else {
		goto L167
	}
L167:
	;
	goto L7
L168:
	;
	if v31 != 0 {
		v26 = v31
		goto L4
	} else {
		goto L169
	}
L169:
	;
	goto L5
L170:
	;
	goto L172
L171:
	;
	goto L3
L172:
	;
	v538 = int32(0)
	v542 = base.AtomicRmwCmpxchg32(m, int32(27585408), v538, v538, int32(2147483647))
	goto L176
L173:
	;
	if v542 != 0 {
		goto L179
	} else {
		goto L180
	}
L175:
	;
	goto L173
L176:
	;
	goto L178
L178:
	;
	goto L175
L179:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27585408))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L21
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	goto L183
L182:
	;
	goto L181
L183:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v556&int32(15) == int32(0) {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	if v697 != 0 {
		goto L233
	} else {
		goto L234
	}
L186:
	;
	goto L184
L187:
	;
	v562 = int32(10)
	v564 = base.AtomicRmwCmpxchg32(m, v17, int32(4), int32(0), v562)
	v697 = v564 & v562
	goto L186
L188:
	;
	goto L189
L189:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v570 = v568 & int32(1073741823)
	v571 = m.G1
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571+int32(4))), 0, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 20, 4)))
	if v570 != v575 {
		goto L194
	} else {
		goto L195
	}
L190:
	;
	v697 = v690
	goto L186
L191:
	;
	v690 = v684
	goto L190
L192:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v660
	v663 = v574 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v663
	v666 = l0 + int32(104)
	if v660 != v663 {
		goto L229
	} else {
		goto L230
	}
L193:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v647 == int32(0) {
		v657 = v644
		goto L192
	} else {
		goto L225
	}
L194:
	;
	v600 = int32(56)
	if v570 == int32(1073741822) {
		v684 = v600
		goto L191
	} else {
		goto L201
	}
L195:
	;
	if v567&int32(8) == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	if v567&int32(3) != int32(1) {
		goto L194
	} else {
		goto L199
	}
L197:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if int32(0) <= v581 {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(0)
	v644 = v568 & int32(1073741824)
	goto L193
L199:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v593) {
		v684 = int32(6)
		goto L191
	} else {
		goto L200
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v593 + int32(1)
	v690 = int32(0)
	goto L190
L201:
	;
	if v570 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	if v567&int32(128) != 0 {
		goto L208
	} else {
		goto L209
	}
L203:
	;
	if v568 == int32(0) {
		goto L202
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v690 = int32(10)
	goto L190
L206:
	;
	if v567&int32(4) != 0 {
		goto L202
	} else {
		goto L207
	}
L207:
	;
	goto L205
L208:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 76, 4)))
	if v612 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	v625 = v575
	goto L210
L210:
	;
	v630 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v568, v625|v568&int32(1073741824))
	if v568 != v630 {
		goto L217
	} else {
		goto L218
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 76, 4))) = int32(-12)
	goto L213
L212:
	;
	goto L213
L213:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 80, 4))) = l0 + int32(104)
	if v617 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v623 = v575 | int32(-2147483648)
	goto L216
L215:
	;
	v623 = v575
	goto L216
L216:
	;
	v625 = v623
	goto L210
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 80, 4))) = int32(0)
	v634 = int32(12)
	if v567&v634 == v634 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	goto L219
L219:
	;
	if v567&int32(8) == int32(0) {
		v657 = v568
		goto L192
	} else {
		goto L224
	}
L220:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v638 != 0 {
		v684 = v600
		goto L191
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v690 = int32(10)
	goto L190
L223:
	;
	goto L222
L224:
	;
	v644 = v568
	goto L193
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 80, 4))) = int32(0)
	if v567&int32(4) != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v656 = int32(56)
	goto L228
L227:
	;
	v656 = int32(10)
	goto L228
L228:
	;
	v690 = v656
	goto L190
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660-int32(4))), 0, 4))) = v666
	goto L231
L230:
	;
	goto L231
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 72, 4))) = v666
	v672 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 80, 4))) = v672
	if v657 == v672 {
		v684 = v672
		goto L191
	} else {
		goto L232
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(0)
	v684 = int32(62)
	goto L191
L233:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v17)
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L21
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v707 = int32(-1000)
	goto L237
L236:
	;
	goto L235
L237:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	if v715 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L249
L239:
	;
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 56, 1))))
	if v716&int32(8) == int32(0) {
		goto L243
	} else {
		goto L244
	}
L240:
	;
	goto L241
L241:
	;
	goto L238
L242:
	;
	v728 = v707 + int32(1)
	if v728 != 0 {
		v707 = v728
		goto L237
	} else {
		goto L248
	}
L243:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v715, int32(0))
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L21
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, v715, int32(0))
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L21
	} else {
		goto L247
	}
L246:
	;
	goto L242
L247:
	;
	goto L242
L248:
	;
	goto L241
L249:
	;
	v730 = int32(27585408)
	goto L253
L250:
	;
	goto L265
L252:
	;
	goto L250
L253:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v742 = int32(1)
	v746 = v741 & int32(2147483647)
	if v746 != v742 {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	if v753 != 0 {
		goto L262
	} else {
		goto L263
	}
L255:
	;
	v749 = v741 - v742
	goto L257
L256:
	;
	v749 = int32(0)
	goto L257
L257:
	;
	if v746 != int32(2147483647) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v753 = v749
	goto L260
L259:
	;
	v753 = int32(0)
	goto L260
L260:
	;
	v755 = base.AtomicRmwCmpxchg32(m, v730, int32(0), v741, v753)
	if v755 != v741 {
		goto L253
	} else {
		goto L261
	}
L261:
	;
	goto L254
L262:
	;
	goto L252
L263:
	;
	v757 = int32(0)
	if base.B2i32(v740 == v757)&base.B2i32(v757 <= v741) != 0 {
		goto L262
	} else {
		goto L264
	}
L264:
	;
	F___wasilibc_futex_wake_wasix(m, v730, v746)
	mBase = m.M
	goto L262
L265:
	;
	v766 = F___pthread_mutex_unlock(m, v17)
	mBase = m.M
	goto L266
L266:
	;
	if v715 != 0 {
		goto L170
	} else {
		goto L268
	}
L268:
	;
	goto L171
L269:
	;
	v787 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	F__ZN10lock_sys_t14deadlock_checkEv(m)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L21
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = int64(0)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+int32(40))), 0, 4)))
	v798 = v794 + v797
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 8, 4)))
	if v799 != 0 {
		goto L274
	} else {
		goto L275
	}
L272:
	;
	v791 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L271
L273:
	;
	if v840 == v794 {
		goto L1
	} else {
		goto L284
	}
L274:
	;
	v802 = v799
	goto L277
L275:
	;
	goto L276
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v798
	v839 = v798
	v840 = int32(0)
	goto L273
L277:
	;
	if base.Ui32(v798) < base.Ui32(v802) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	goto L276
L279:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v794, v802)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L21
	} else {
		goto L282
	}
L280:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(36))), 0, 4)))
	if base.Ui32(v802+v814) < base.Ui32(v798) {
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v819 = v798 - v802
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(36))), 0, 4))) = v819
	v839 = v819
	v840 = v802
	goto L273
L282:
	;
	if v821 != 0 {
		v802 = v821
		goto L277
	} else {
		goto L283
	}
L283:
	;
	goto L278
L284:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(40))), 0, 4)))
	if v839 != v852 {
		goto L1
	} else {
		goto L285
	}
L285:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v794, v840)
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L21
	} else {
		goto L286
	}
L286:
	;
	goto L1
L287:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v928 = m.ExcPending
	if v928 != 0 {
		goto L21
	} else {
		goto L303
	}
L288:
	;
	v881 = v874
	goto L291
L289:
	;
	goto L290
L290:
	;
	return
L291:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v888 == int32(0) {
		goto L287
	} else {
		goto L293
	}
L292:
	;
	goto L290
L293:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v892 = v881 + v891
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 4, 4)))
	if v893 != 0 {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	if v899 != 0 {
		goto L298
	} else {
		goto L299
	}
L295:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+v891)), 0, 4))) = v895
	v899 = v895
	goto L294
L296:
	;
	goto L297
L297:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 4))) = v897
	v899 = v897
	goto L294
L298:
	;
	v901 = v899 + v891
	goto L300
L299:
	;
	v901 = l0 + int32(1312)
	goto L300
L300:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 4, 4))) = v902
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 8))) = int64(0)
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4))) = v906 - int32(1)
	F__Z19dict_mem_table_freeP12dict_table_t(m, v881)
	mBase = m.M
	v911 = m.ExcPending
	if v911 != 0 {
		goto L21
	} else {
		goto L301
	}
L301:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if v912 != 0 {
		v881 = v912
		goto L291
	} else {
		goto L302
	}
L302:
	;
	goto L292
L303:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN5trx_t14commit_cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int64
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	v7 = m.G0
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	switch int32(base.Ui32(v8)>>(uint(int32(5))%32)) & int32(3) {
	case 0:
		goto L1
	default:
		goto L4
	case 3:
		goto L3
	}
L1:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v113 != 0 {
		goto L44
	} else {
		goto L45
	}
L2:
	;
	v60 = l0 + int32(1756)
	if v54 == v60 {
		goto L1
	} else {
		goto L21
	}
L3:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v54 = v52
	goto L2
L4:
	;
	if v8&int32(24) != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v17 = l0 + int32(1756)
	if v15 == v17 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v21 = v15
	goto L7
L7:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8)))
	if v25 < int64(0) {
		v54 = v15
		goto L2
	} else {
		goto L9
	}
L8:
	;
	goto L1
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v47 != v17 {
		v21 = v47
		goto L7
	} else {
		goto L20
	}
L11:
	;
	v32 = v28
	goto L14
L12:
	;
	goto L13
L13:
	;
	v38 = v21
	goto L17
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v35 != 0 {
		v32 = v35
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v47 = v32
	goto L10
L17:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v38 != v43 {
		v38 = v42
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v47 = v42
	goto L10
L19:
	;
	goto L18
L20:
	;
	goto L8
L21:
	;
	v63 = v54
	goto L22
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	if v68 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L1
L24:
	;
	v69 = F__ZN16row_merge_bulk_tD2Ev(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v83 != 0 {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	return
L28:
	;
	if v69 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L26
L30:
	;
	F_dlfree(m, v69)
	mBase = m.M
	goto L29
L31:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v74 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v78 = F_malloc_usable_size(m, v69)
	mBase = m.M
	v81 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v78))
	goto L30
L33:
	;
	if v101 != v60 {
		v63 = v101
		goto L22
	} else {
		goto L43
	}
L34:
	;
	v86 = v83
	goto L37
L35:
	;
	goto L36
L36:
	;
	v92 = v63
	goto L40
L37:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v90 != 0 {
		v86 = v90
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v101 = v86
	goto L33
L40:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v92 != v98 {
		v92 = v97
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v101 = v97
	goto L33
L42:
	;
	goto L41
L43:
	;
	goto L23
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4))) = int32(0)
	v118 = base.AtomicRmwAdd32(m, int32(36), int32(18739840), v113)
	goto L46
L45:
	;
	goto L46
L46:
	;
	goto L47
L47:
	;
	v120 = l0 + int32(88)
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	if v127&int32(15) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	if v268 != 0 {
		goto L97
	} else {
		goto L98
	}
L50:
	;
	goto L48
L51:
	;
	v133 = int32(10)
	v135 = base.AtomicRmwCmpxchg32(m, v120, int32(4), int32(0), v133)
	v268 = v135 & v133
	goto L50
L52:
	;
	goto L53
L53:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v141 = v139 & int32(1073741823)
	v142 = m.G1
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(4))), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 20, 4)))
	if v141 != v146 {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	v268 = v261
	goto L50
L55:
	;
	v261 = v255
	goto L54
L56:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4))) = v231
	v234 = v145 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4))) = v234
	v237 = l0 + int32(104)
	if v231 != v234 {
		goto L93
	} else {
		goto L94
	}
L57:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	if v218 == int32(0) {
		v228 = v215
		goto L56
	} else {
		goto L89
	}
L58:
	;
	v171 = int32(56)
	if v141 == int32(1073741822) {
		v255 = v171
		goto L55
	} else {
		goto L65
	}
L59:
	;
	if v138&int32(8) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if v138&int32(3) != int32(1) {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4)))
	if int32(0) <= v152 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4))) = int32(0)
	v215 = v139 & int32(1073741824)
	goto L57
L63:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v164) {
		v255 = int32(6)
		goto L55
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4))) = v164 + int32(1)
	v261 = int32(0)
	goto L54
L65:
	;
	if v141 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v138&int32(128) != 0 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	if v139 == int32(0) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v261 = int32(10)
	goto L54
L70:
	;
	if v138&int32(4) != 0 {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 76, 4)))
	if v183 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v196 = v146
	goto L74
L74:
	;
	v201 = base.AtomicRmwCmpxchg32(m, v120, int32(4), v139, v196|v139&int32(1073741824))
	if v139 != v201 {
		goto L81
	} else {
		goto L82
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 76, 4))) = int32(-12)
	goto L77
L76:
	;
	goto L77
L77:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 80, 4))) = l0 + int32(104)
	if v188 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v194 = v146 | int32(-2147483648)
	goto L80
L79:
	;
	v194 = v146
	goto L80
L80:
	;
	v196 = v194
	goto L74
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 80, 4))) = int32(0)
	v205 = int32(12)
	if v138&v205 == v205 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	if v138&int32(8) == int32(0) {
		v228 = v139
		goto L56
	} else {
		goto L88
	}
L84:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	if v209 != 0 {
		v255 = v171
		goto L55
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v261 = int32(10)
	goto L54
L87:
	;
	goto L86
L88:
	;
	v215 = v139
	goto L57
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 80, 4))) = int32(0)
	if v138&int32(4) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v227 = int32(56)
	goto L92
L91:
	;
	v227 = int32(10)
	goto L92
L92:
	;
	v261 = v227
	goto L54
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231-int32(4))), 0, 4))) = v237
	goto L95
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 72, 4))) = v237
	v243 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 80, 4))) = v243
	if v228 == v243 {
		v255 = v243
		goto L55
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4))) = int32(0)
	v255 = int32(62)
	goto L55
L97:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v120)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L27
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v274 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v274))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v274)
	v281 = l0 + int32(1752)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	if v282 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L99
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4))) = l0 + int32(1756)
	v291 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 8))) = v291
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	v294 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v294))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8951523)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 1))) = uint8(v294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4))) = int32(91118598)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v294
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))) = uint8(v294)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = v291
	v317, v317__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(1512), v317, v317__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 193, 2))) = uint16(v294)
	v325 = v293&int32(132) | int32(26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))) = uint8(v325)
	goto L105
L102:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v281, v283)
	mBase = m.M
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v281, v285)
	mBase = m.M
	F___wrap_free(m, v282)
	mBase = m.M
	goto L104
L103:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	v327 = F___pthread_mutex_unlock(m, v120)
	mBase = m.M
	goto L106
L106:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v331 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	goto L112
L110:
	;
	goto L111
L111:
	;
	return
L112:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733051), int32(8701352), int32(1809))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L27
	} else {
		goto L116
	}
L115:
	;
	goto L108
L116:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
