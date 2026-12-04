package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition18prepare_blob_fieldEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v11) < base.Ui64(int64(65533)) {
		v57 = int32(0)
		v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
		if v58&int32(16) == v57 {
			v125 = v57
			m.G0 = v9 + int32(544)
			return v125
		} else {
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if v63 == int64(0) {
				v125 = v57
				m.G0 = v9 + int32(544)
				return v125
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4)))
				v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					if v69 == int32(252) {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if base.Ui32(v88) < base.Ui32(int32(256)) {
							v100 = int32(18770100)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(65536)) {
								v100 = int32(18770136)
							} else {
								if base.Ui32(v88) < base.Ui32(int32(16777216)) {
									v99 = int32(18770112)
								} else {
									v99 = int32(18770124)
								}
								v100 = v99
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
						v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							v125 = v57
							m.G0 = v9 + int32(544)
							return v125
						}
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
						v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, v73)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v76 == int32(249) {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if base.Ui32(v88) < base.Ui32(int32(256)) {
									v100 = int32(18770100)
								} else {
									if base.Ui32(v88) < base.Ui32(int32(65536)) {
										v100 = int32(18770136)
									} else {
										if base.Ui32(v88) < base.Ui32(int32(16777216)) {
											v99 = int32(18770112)
										} else {
											v99 = int32(18770124)
										}
										v100 = v99
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
								v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									v125 = v57
									m.G0 = v9 + int32(544)
									return v125
								}
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
								v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									if v83 != int32(250) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v125 = v57
										m.G0 = v9 + int32(544)
										return v125
									} else {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										if base.Ui32(v88) < base.Ui32(int32(256)) {
											v100 = int32(18770100)
										} else {
											if base.Ui32(v88) < base.Ui32(int32(65536)) {
												v100 = int32(18770136)
											} else {
												if base.Ui32(v88) < base.Ui32(int32(16777216)) {
													v99 = int32(18770112)
												} else {
													v99 = int32(18770124)
												}
												v100 = v99
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
										v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v125 = v57
											m.G0 = v9 + int32(544)
											return v125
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
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		if v14&int32(16) != 0 {
			v57 = int32(0)
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
			if v58&int32(16) == v57 {
				v125 = v57
				m.G0 = v9 + int32(544)
				return v125
			} else {
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				if v63 == int64(0) {
					v125 = v57
					m.G0 = v9 + int32(544)
					return v125
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4)))
					v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						if v69 == int32(252) {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v100 = int32(18770100)
							} else {
								if base.Ui32(v88) < base.Ui32(int32(65536)) {
									v100 = int32(18770136)
								} else {
									if base.Ui32(v88) < base.Ui32(int32(16777216)) {
										v99 = int32(18770112)
									} else {
										v99 = int32(18770124)
									}
									v100 = v99
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
							v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								v125 = v57
								m.G0 = v9 + int32(544)
								return v125
							}
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
							v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, v73)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 == int32(249) {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									if base.Ui32(v88) < base.Ui32(int32(256)) {
										v100 = int32(18770100)
									} else {
										if base.Ui32(v88) < base.Ui32(int32(65536)) {
											v100 = int32(18770136)
										} else {
											if base.Ui32(v88) < base.Ui32(int32(16777216)) {
												v99 = int32(18770112)
											} else {
												v99 = int32(18770124)
											}
											v100 = v99
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
									v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
										v125 = v57
										m.G0 = v9 + int32(544)
										return v125
									}
								} else {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
									v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										if v83 != int32(250) {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v125 = v57
											m.G0 = v9 + int32(544)
											return v125
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											if base.Ui32(v88) < base.Ui32(int32(256)) {
												v100 = int32(18770100)
											} else {
												if base.Ui32(v88) < base.Ui32(int32(65536)) {
													v100 = int32(18770136)
												} else {
													if base.Ui32(v88) < base.Ui32(int32(16777216)) {
														v99 = int32(18770112)
													} else {
														v99 = int32(18770124)
													}
													v100 = v99
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
											v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
												v125 = v57
												m.G0 = v9 + int32(544)
												return v125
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
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
			if v17&int32(96) != 0 {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v113
				v116 = base.I32_div_u_s(int32(65532), v112)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v116
				F_my_error(m, int32(1074), int32(0), v9+int32(16))
				mBase = m.M
				v123 = m.ExcPending
				if v123 != 0 {
					return int32(0)
				} else {
					v125 = int32(1)
					m.G0 = v9 + int32(544)
					return v125
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18770136)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v14 | int32(16)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 984, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v33 = base.B2i32(v31 == int32(18521900))
				if v31 == int32(18521900) {
					v34 = int32(8797075)
				} else {
					v34 = int32(8722912)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v34
				if v31 == int32(18521900) {
					v38 = int32(8718396)
				} else {
					v38 = int32(8745384)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
				v44 = F_my_snprintf(m, v9+int32(32), int32(512), v27, v9)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(0), int32(1246), v9+int32(32))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v57 = int32(0)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
						if v58&int32(16) == v57 {
							v125 = v57
							m.G0 = v9 + int32(544)
							return v125
						} else {
							v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							if v63 == int64(0) {
								v125 = v57
								m.G0 = v9 + int32(544)
								return v125
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4)))
								v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									if v69 == int32(252) {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										if base.Ui32(v88) < base.Ui32(int32(256)) {
											v100 = int32(18770100)
										} else {
											if base.Ui32(v88) < base.Ui32(int32(65536)) {
												v100 = int32(18770136)
											} else {
												if base.Ui32(v88) < base.Ui32(int32(16777216)) {
													v99 = int32(18770112)
												} else {
													v99 = int32(18770124)
												}
												v100 = v99
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
										v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
											v125 = v57
											m.G0 = v9 + int32(544)
											return v125
										}
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
										v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, v73)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											if v76 == int32(249) {
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												if base.Ui32(v88) < base.Ui32(int32(256)) {
													v100 = int32(18770100)
												} else {
													if base.Ui32(v88) < base.Ui32(int32(65536)) {
														v100 = int32(18770136)
													} else {
														if base.Ui32(v88) < base.Ui32(int32(16777216)) {
															v99 = int32(18770112)
														} else {
															v99 = int32(18770124)
														}
														v100 = v99
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
												v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
													v125 = v57
													m.G0 = v9 + int32(544)
													return v125
												}
											} else {
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
												v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return int32(0)
												} else {
													if v83 != int32(250) {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
														v125 = v57
														m.G0 = v9 + int32(544)
														return v125
													} else {
														v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														if base.Ui32(v88) < base.Ui32(int32(256)) {
															v100 = int32(18770100)
														} else {
															if base.Ui32(v88) < base.Ui32(int32(65536)) {
																v100 = int32(18770136)
															} else {
																if base.Ui32(v88) < base.Ui32(int32(16777216)) {
																	v99 = int32(18770112)
																} else {
																	v99 = int32(18770124)
																}
																v100 = v99
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
														v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
														v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 440, 4)))
														v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v100, int32(0))
														mBase = m.M
														v106 = m.ExcPending
														if v106 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v105
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
															v125 = v57
															m.G0 = v9 + int32(544)
															return v125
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
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v11
	v13 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 332, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v14, l1, l2, l0, int32(2), v9+int32(12))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v51 = v13
			m.G0 = v9 + int32(16)
			return v51
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 344, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int64) int32)(m, v24, l0, int32(0), int64(16))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v51 = v13
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					if v31&int32(1) != 0 {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v34 == int32(0) {
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v37 | int32(32768)
						}
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v37 | int32(32768)
					}
					v41 = int32(0)
					if v31&int32(4096) == v41 {
						v51 = v41
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v46 | int32(16384)
						v51 = v41
					}
				}
				m.G0 = v9 + int32(16)
				return v51
			}
		}
	}
}
func F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(int64(7)) <= base.Ui64(v9) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(6)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
		F_my_error(m, int32(1426), int32(0), v7)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(base.Ui64(int64(6)) < base.Ui64(v9))
		}
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))) = uint16(v9)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v9 + base.I64_extend_i32_u(l1+base.B2i32(v9 != int64(0)))
		m.G0 = v7 + int32(16)
		return base.B2i32(base.Ui64(int64(6)) < base.Ui64(v9))
	}
}
