package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN31select_max_min_finder_subselect10cmp_nativeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int64
	_ = v13
	var v27 int32
	_ = v27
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
	var v50 int32
	_ = v50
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(208)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 2))) = uint16(v2)
	v13 = int64(343597383680)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = v7 + int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(26)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = v13
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v27, int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		v79 = int32(m.ExcTag)
		v80 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
		if v83 == int32(1) {
			v86 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			F_my_free(m, v88)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
				if v99 == int32(1) {
					v102 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
					F_my_free(m, v104)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v79)
						m.ExcVals[0] = uint64(v80)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
			if v99 == int32(1) {
				v102 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
				F_my_free(m, v104)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v79)
						m.ExcVals[0] = uint64(v80)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v79)
					m.ExcVals[0] = uint64(v80)
					m.ExcPending = 1
				}
				return int32(0)
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 152, 4)))
		v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, v33, v34, v7+int32(108))
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			v79 = int32(m.ExcTag)
			v80 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
			if v83 == int32(1) {
				v86 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				F_my_free(m, v88)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
					if v99 == int32(1) {
						v102 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
						F_my_free(m, v104)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
				if v99 == int32(1) {
					v102 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
					F_my_free(m, v104)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v79)
						m.ExcVals[0] = uint64(v80)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 152, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, v31, v41, v7+int32(8))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v79 = int32(m.ExcTag)
				v80 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
				if v83 == int32(1) {
					v86 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					F_my_free(m, v88)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
						if v99 == int32(1) {
							v102 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
							F_my_free(m, v104)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v79)
									m.ExcVals[0] = uint64(v80)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
					if v99 == int32(1) {
						v102 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
						F_my_free(m, v104)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				if v39 != 0 {
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
					v119 = v46 ^ v48
					v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
					if v120 == int32(1) {
						v123 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v123)
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
						F_my_free(m, v125)
						mBase = m.M
						v127 = m.ExcPending
						if v127 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
							if v134 == int32(1) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(208)
									return v119 & int32(1)
								}
							} else {
								m.G0 = v7 + int32(208)
								return v119 & int32(1)
							}
						}
					} else {
						v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
						if v134 == int32(1) {
							v137 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
							F_my_free(m, v139)
							mBase = m.M
							v141 = m.ExcPending
							if v141 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(208)
								return v119 & int32(1)
							}
						} else {
							m.G0 = v7 + int32(208)
							return v119 & int32(1)
						}
					}
				} else {
					if v46 != 0 {
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
						v119 = v50 ^ int32(1)
						v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
						if v120 == int32(1) {
							v123 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v123)
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
							F_my_free(m, v125)
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
								if v134 == int32(1) {
									v137 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
									F_my_free(m, v139)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v7 + int32(208)
										return v119 & int32(1)
									}
								} else {
									m.G0 = v7 + int32(208)
									return v119 & int32(1)
								}
							}
						} else {
							v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
							if v134 == int32(1) {
								v137 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
								F_my_free(m, v139)
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(208)
									return v119 & int32(1)
								}
							} else {
								m.G0 = v7 + int32(208)
								return v119 & int32(1)
							}
						}
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 4)))
						v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v53)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							v79 = int32(m.ExcTag)
							v80 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
							if v83 == int32(1) {
								v86 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
								F_my_free(m, v88)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
									if v99 == int32(1) {
										v102 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
										F_my_free(m, v104)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v79)
												m.ExcVals[0] = uint64(v80)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v79)
											m.ExcVals[0] = uint64(v80)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
								if v99 == int32(1) {
									v102 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
									F_my_free(m, v104)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v79)
											m.ExcVals[0] = uint64(v80)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v79)
										m.ExcVals[0] = uint64(v80)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 548, 4)))
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
							if v60 == int32(1) {
								v67 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v56, v7+int32(108), v7+int32(8))
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									v79 = int32(m.ExcTag)
									v80 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v83 == int32(1) {
										v86 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v88)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v98 = m.ExcPending
											if v98 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
											if v99 == int32(1) {
												v102 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
												F_my_free(m, v104)
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v112 = m.ExcPending
													if v112 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v79)
														m.ExcVals[0] = uint64(v80)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v79)
													m.ExcVals[0] = uint64(v80)
													m.ExcPending = 1
												}
												return int32(0)
											}
										}
									} else {
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
										if v99 == int32(1) {
											v102 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
											F_my_free(m, v104)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v79)
													m.ExcVals[0] = uint64(v80)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v79)
												m.ExcVals[0] = uint64(v80)
												m.ExcPending = 1
											}
											return int32(0)
										}
									}
								} else {
									v119 = base.B2i32(int32(0) < v67)
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v120 == int32(1) {
										v123 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v123)
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v125)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
											if v134 == int32(1) {
												v137 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
												F_my_free(m, v139)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v7 + int32(208)
													return v119 & int32(1)
												}
											} else {
												m.G0 = v7 + int32(208)
												return v119 & int32(1)
											}
										}
									} else {
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
										if v134 == int32(1) {
											v137 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
											F_my_free(m, v139)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v7 + int32(208)
												return v119 & int32(1)
											}
										} else {
											m.G0 = v7 + int32(208)
											return v119 & int32(1)
										}
									}
								}
							} else {
								v75 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v56, v7+int32(108), v7+int32(8))
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									v79 = int32(m.ExcTag)
									v80 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v83 == int32(1) {
										v86 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v86)
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v88)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v98 = m.ExcPending
											if v98 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
											if v99 == int32(1) {
												v102 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
												F_my_free(m, v104)
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v112 = m.ExcPending
													if v112 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v79)
														m.ExcVals[0] = uint64(v80)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v79)
													m.ExcVals[0] = uint64(v80)
													m.ExcPending = 1
												}
												return int32(0)
											}
										}
									} else {
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
										if v99 == int32(1) {
											v102 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v102)
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
											F_my_free(m, v104)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v79)
													m.ExcVals[0] = uint64(v80)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v79)
												m.ExcVals[0] = uint64(v80)
												m.ExcPending = 1
											}
											return int32(0)
										}
									}
								} else {
									v119 = int32(base.Ui32(v75) >> (uint(int32(31)) % 32))
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v120 == int32(1) {
										v123 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))) = uint8(v123)
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
										F_my_free(m, v125)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
											if v134 == int32(1) {
												v137 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
												F_my_free(m, v139)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v7 + int32(208)
													return v119 & int32(1)
												}
											} else {
												m.G0 = v7 + int32(208)
												return v119 & int32(1)
											}
										}
									} else {
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))))
										if v134 == int32(1) {
											v137 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 1))) = uint8(v137)
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
											F_my_free(m, v139)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v7 + int32(208)
												return v119 & int32(1)
											}
										} else {
											m.G0 = v7 + int32(208)
											return v119 & int32(1)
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
func F__ZN31select_max_min_finder_subselect7cmp_intEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v6, int32(0))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int64)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int64)(m, v10)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
				if v24 == int32(1) {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 74, 1))))
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
					v41 = base.B2i32(v27 != v28)
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 74, 1))))
					if v30 == int32(1) {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
						v41 = v33 ^ int32(1)
					} else {
						v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
						if v37 == int32(1) {
							v41 = base.B2i32(v21 < v17)
						} else {
							v41 = base.B2i32(v17 < v21)
						}
					}
				}
				return v41 & int32(1)
			}
		}
	}
}
