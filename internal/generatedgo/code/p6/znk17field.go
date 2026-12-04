package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Field_assoc_array14element_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	if l2 == v4 {
		v91 = v4
		m.G0 = v7 + int32(32)
		return v91
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18521900)
		v13, v13__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(12), v13, v13__h)
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v16)
		v20 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l2, v7+int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			v43 = int32(m.ExcTag)
			v44 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
			if v47 == int32(1) {
				v50 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				F_my_free(m, v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v43)
						m.ExcVals[0] = uint64(v44)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v43)
					m.ExcVals[0] = uint64(v44)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			if v20 != 0 {
				v74 = v4
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v75 != int32(1) {
					v91 = v74
					m.G0 = v7 + int32(32)
					return v91
				} else {
					v78 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v80)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v91 = v74
						m.G0 = v7 + int32(32)
						return v91
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = F_tree_search(m, l0+int32(148), v7+int32(8), v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					v43 = int32(m.ExcTag)
					v44 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v47 == int32(1) {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v43)
								m.ExcVals[0] = uint64(v44)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v43)
							m.ExcVals[0] = uint64(v44)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v29 == int32(0) {
						v74 = v4
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v75 != int32(1) {
							v91 = v74
							m.G0 = v7 + int32(32)
							return v91
						} else {
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v80)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v91 = v74
								m.G0 = v7 + int32(32)
								return v91
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v29 + int32(24)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							v43 = int32(m.ExcTag)
							v44 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v47 == int32(1) {
								v50 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v52)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v43)
										m.ExcVals[0] = uint64(v44)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v43)
									m.ExcVals[0] = uint64(v44)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
							if v64 == int32(0) {
								v74 = v4
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v75 != int32(1) {
									v91 = v74
									m.G0 = v7 + int32(32)
									return v91
								} else {
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v80)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v91 = v74
										m.G0 = v7 + int32(32)
										return v91
									}
								}
							} else {
								v70 = F___dynamic_cast(m, v64, int32(16886728), int32(16280060), int32(-2))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									v74 = v70
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
									if v75 != int32(1) {
										v91 = v74
										m.G0 = v7 + int32(32)
										return v91
									} else {
										v78 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										F_my_free(m, v80)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v91 = v74
											m.G0 = v7 + int32(32)
											return v91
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
