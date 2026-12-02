package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN31select_max_min_finder_subselect7cmp_strEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v31 int32
	_ = v31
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	v2 = int32(0)
	v6, v6__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v12
	base.Simd_p_v128_store(m, v10, int32(28), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v12
	base.Simd_p_v128_store(m, v10, int32(4), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 2))) = uint16(v2)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v25, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v77 = int32(m.ExcTag)
		v78 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
		if v81 == int32(1) {
			v84 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v84)
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			F_my_free(m, v86)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
				if v97 == int32(1) {
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
					F_my_free(m, v102)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v77)
							m.ExcVals[0] = uint64(v78)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v77)
						m.ExcVals[0] = uint64(v78)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
			if v97 == int32(1) {
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
				F_my_free(m, v102)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v77)
						m.ExcVals[0] = uint64(v78)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v77)
					m.ExcVals[0] = uint64(v78)
					m.ExcPending = 1
				}
				return int32(0)
			}
		}
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
		v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v31, v10+int32(24))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			v77 = int32(m.ExcTag)
			v78 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
			if v81 == int32(1) {
				v84 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v84)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				F_my_free(m, v86)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
					if v97 == int32(1) {
						v100 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						F_my_free(m, v102)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v77)
								m.ExcVals[0] = uint64(v78)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v77)
							m.ExcVals[0] = uint64(v78)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
				if v97 == int32(1) {
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
					F_my_free(m, v102)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v77)
							m.ExcVals[0] = uint64(v78)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v77)
						m.ExcVals[0] = uint64(v78)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, v29, v10)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v77 = int32(m.ExcTag)
				v78 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
				if v81 == int32(1) {
					v84 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v84)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					F_my_free(m, v86)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
						if v97 == int32(1) {
							v100 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							F_my_free(m, v102)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v77)
									m.ExcVals[0] = uint64(v78)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v77)
								m.ExcVals[0] = uint64(v78)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
					if v97 == int32(1) {
						v100 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						F_my_free(m, v102)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v77)
								m.ExcVals[0] = uint64(v78)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v77)
							m.ExcVals[0] = uint64(v78)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
				if v43 == int32(1) {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
					v118 = base.B2i32(v46 != v47)
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
					if v119 == int32(1) {
						v122 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v122)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
						F_my_free(m, v124)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v132 = m.ExcPending
							if v132 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
							if v133 == int32(1) {
								v136 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
								F_my_free(m, v138)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(48)
									return v118 & int32(1)
								}
							} else {
								m.G0 = v10 + int32(48)
								return v118 & int32(1)
							}
						}
					} else {
						v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
						if v133 == int32(1) {
							v136 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							F_my_free(m, v138)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(48)
								return v118 & int32(1)
							}
						} else {
							m.G0 = v10 + int32(48)
							return v118 & int32(1)
						}
					}
				} else {
					v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
					if v49 == int32(1) {
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
						v118 = v52 ^ int32(1)
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
						if v119 == int32(1) {
							v122 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v122)
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							F_my_free(m, v124)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
								if v133 == int32(1) {
									v136 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
									F_my_free(m, v138)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(48)
										return v118 & int32(1)
									}
								} else {
									m.G0 = v10 + int32(48)
									return v118 & int32(1)
								}
							}
						} else {
							v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
							if v133 == int32(1) {
								v136 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
								F_my_free(m, v138)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(48)
									return v118 & int32(1)
								}
							} else {
								m.G0 = v10 + int32(48)
								return v118 & int32(1)
							}
						}
					} else {
						if v40 != 0 {
							v58 = v40 + int32(4)
						} else {
							v58 = int32(0)
						}
						if v36 != 0 {
							v62 = v36 + int32(4)
						} else {
							v62 = int32(0)
						}
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
						if v64 == int32(1) {
							v67 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v62, v58, v63)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v77 = int32(m.ExcTag)
								v78 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
								if v81 == int32(1) {
									v84 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v84)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									F_my_free(m, v86)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
										if v97 == int32(1) {
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
											F_my_free(m, v102)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v77)
													m.ExcVals[0] = uint64(v78)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v77)
												m.ExcVals[0] = uint64(v78)
												m.ExcPending = 1
											}
											return int32(0)
										}
									}
								} else {
									v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
									if v97 == int32(1) {
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
										F_my_free(m, v102)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v110 = m.ExcPending
											if v110 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v77)
												m.ExcVals[0] = uint64(v78)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v77)
											m.ExcVals[0] = uint64(v78)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								v118 = base.B2i32(int32(0) < v67)
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
										if v133 == int32(1) {
											v136 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
											F_my_free(m, v138)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(48)
												return v118 & int32(1)
											}
										} else {
											m.G0 = v10 + int32(48)
											return v118 & int32(1)
										}
									}
								} else {
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
									if v133 == int32(1) {
										v136 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
										F_my_free(m, v138)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(48)
											return v118 & int32(1)
										}
									} else {
										m.G0 = v10 + int32(48)
										return v118 & int32(1)
									}
								}
							}
						} else {
							v71 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v62, v58, v63)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								v77 = int32(m.ExcTag)
								v78 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
								if v81 == int32(1) {
									v84 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v84)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									F_my_free(m, v86)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
										if v97 == int32(1) {
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
											F_my_free(m, v102)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v77)
													m.ExcVals[0] = uint64(v78)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v77)
												m.ExcVals[0] = uint64(v78)
												m.ExcPending = 1
											}
											return int32(0)
										}
									}
								} else {
									v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
									if v97 == int32(1) {
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v100)
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
										F_my_free(m, v102)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v110 = m.ExcPending
											if v110 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v77)
												m.ExcVals[0] = uint64(v78)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v77)
											m.ExcVals[0] = uint64(v78)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								v118 = int32(base.Ui32(v71) >> (uint(int32(31)) % 32))
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
										if v133 == int32(1) {
											v136 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
											F_my_free(m, v138)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(48)
												return v118 & int32(1)
											}
										} else {
											m.G0 = v10 + int32(48)
											return v118 & int32(1)
										}
									}
								} else {
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
									if v133 == int32(1) {
										v136 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v136)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
										F_my_free(m, v138)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v146 = m.ExcPending
											if v146 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(48)
											return v118 & int32(1)
										}
									} else {
										m.G0 = v10 + int32(48)
										return v118 & int32(1)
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
