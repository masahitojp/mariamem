package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v4 | int32(2)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32) int32)(m, v8, l1, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F__Z17collect_ulonglongPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(800)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v4)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
	if v20 == int32(1) {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v27 = int32(44)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v27)
		v32 = F__ZN6String6appendEPKcm(m, v26, v10+int32(799), int32(1))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			v109 = int32(m.ExcTag)
			v110 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v113 == int32(1) {
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v118)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v38 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v38)
			v43 = F__ZN6String6appendEPKcm(m, v37, v10+int32(799), int32(1))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v113 == int32(1) {
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v118)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v49 = m.G1
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(372))), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2484, 4)))
				v54 = F__ZN6String7set_intExbPK15charset_info_st(m, v10+int32(8), v47, int32(1), v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v113 == int32(1) {
						v116 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v118)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					if v56 == int32(0) {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v96 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
						v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v130 == int32(1) {
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v135)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
						v62 = v61 + v56
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
						if base.Ui32(v63) <= base.Ui32(v62) {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
							if base.Ui32(v65) <= base.Ui32(int32(4095)) {
								v71 = v65<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v71
								v73 = v71
							} else {
								v73 = v65
							}
							v77 = F__ZN13Binary_string11realloc_rawEm(m, v60+int32(4), v73+v62)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v77 != 0 {
								} else {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									v82 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
									if v56 != 0 {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
										base.MemoryCopy(m, v84+v85, v59, v56)
									} else {
									}
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
								}
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v96 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
								v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v113 == int32(1) {
										v116 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v118)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v109)
												m.ExcVals[0] = uint64(v110)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v130 == int32(1) {
										v133 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v135)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v143 = m.ExcPending
											if v143 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(800)
											return int32(0)
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								}
							}
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v82 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
							if v56 != 0 {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								base.MemoryCopy(m, v84+v85, v59, v56)
							} else {
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v96 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
							v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v130 == int32(1) {
									v133 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v135)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	} else {
		v34 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v34)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v38 = int32(39)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v38)
		v43 = F__ZN6String6appendEPKcm(m, v37, v10+int32(799), int32(1))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			v109 = int32(m.ExcTag)
			v110 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v113 == int32(1) {
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v118)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v49 = m.G1
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(372))), 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2484, 4)))
			v54 = F__ZN6String7set_intExbPK15charset_info_st(m, v10+int32(8), v47, int32(1), v53)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v113 == int32(1) {
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v118)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
				if v56 == int32(0) {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v96 = int32(39)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
					v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						v109 = int32(m.ExcTag)
						v110 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v113 == int32(1) {
							v116 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v118)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v130 == int32(1) {
							v133 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v135)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						} else {
							m.G0 = v10 + int32(800)
							return int32(0)
						}
					}
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					v62 = v61 + v56
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
					if base.Ui32(v63) <= base.Ui32(v62) {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
						if base.Ui32(v65) <= base.Ui32(int32(4095)) {
							v71 = v65<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v71
							v73 = v71
						} else {
							v73 = v65
						}
						v77 = F__ZN13Binary_string11realloc_rawEm(m, v60+int32(4), v73+v62)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v77 != 0 {
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
								v82 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
								if v56 != 0 {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									base.MemoryCopy(m, v84+v85, v59, v56)
								} else {
								}
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
							}
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v96 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
							v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v130 == int32(1) {
									v133 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v135)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							}
						}
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
						v82 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
						if v56 != 0 {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							base.MemoryCopy(m, v84+v85, v59, v56)
						} else {
						}
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v96 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
						v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v130 == int32(1) {
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v135)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_(m, l0, int32(9), int32(0), l1, l2, l3)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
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
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v220 int64
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int64
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v331 int64
	_ = v331
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v492 int32
	_ = v492
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v513 int64
	_ = v513
	var v515 int64
	_ = v515
	var v518 int64
	_ = v518
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v555 int32
	_ = v555
	var v581 int32
	_ = v581
	var v593 int32
	_ = v593
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	v7 = int32(0)
	v23 = m.G0
	v25 = v23 + int32(-64)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v7
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = l5
	goto L3
L2:
	;
	v30 = v27
	goto L3
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	m.G0 = v25 - int32(-64)
	return v700
L5:
	;
	v644 = int32(0)
	switch l3 {
	case 0:
		goto L193
	case 1:
		goto L192
	default:
		v700 = v644
		goto L4
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v607
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v700 = v604
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	v700 = v593
	goto L4
L8:
	;
	v581 = v492
	v593 = v504 + int32(4)
	goto L7
L9:
	;
	v604 = v546 + int32(4)
	v607 = v555
	goto L6
L10:
	;
	if v45 != 0 {
		goto L5
	} else {
		goto L181
	}
L11:
	;
	if v30 == int32(0) {
		goto L5
	} else {
		goto L175
	}
L12:
	;
	return int32(0)
L13:
	;
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v30 == int32(0) {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	if v39 != int32(12) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v46 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v55 = l1
	v61 = v7
	v64 = int32(0)
	v65 = v7
	v71 = v7
	v73 = v7
	goto L21
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v78 = v76 + int32(4)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 396, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v79)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L12
	} else {
		goto L28
	}
L22:
	;
	if v377 != 0 {
		v700 = v377
		goto L4
	} else {
		goto L141
	}
L23:
	;
	goto L22
L24:
	;
	v375 = v64 + int32(1)
	if v30 != v375 {
		v55 = v76
		v61 = v368
		v64 = v375
		v65 = v371
		v71 = v372
		v73 = v373
		goto L21
	} else {
		goto L140
	}
L25:
	;
	v368 = v61
	v371 = v78
	v372 = v64
	v373 = v367
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
	if v229 != 0 {
		goto L137
	} else {
		goto L138
	}
L27:
	;
	if v45 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L129
	}
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v82)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	if v86 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 112, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v79)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L12
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 4)))
	if v100 == int32(0) {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L37
	}
L33:
	;
	if v90 != int32(12) {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 856, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v79)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L12
	} else {
		goto L35
	}
L35:
	;
	if v96 != int32(2) {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	if v45 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 128, 4)))
	if v103 == int32(0) {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 128, 8)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v220), base.I32_wrap_i64(int64(base.Ui64(v220)>>(uint(int64(32))%64))), v46, v52, int32(0))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L12
	} else {
		goto L88
	}
L41:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 120, 4)))
	if v106 == int32(0) {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L42
	}
L42:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 128, 8)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v110), base.I32_wrap_i64(int64(base.Ui64(v110)>>(uint(int64(32))%64))), v46, v52, int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L12
	} else {
		goto L43
	}
L43:
	;
	if v119 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L44
	}
L44:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 120, 8)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 108, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v122, base.I32_wrap_i64(v123), base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(int64(32))%64))), v45, v51, int32(0))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L12
	} else {
		goto L45
	}
L45:
	;
	if v131 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L46
	}
L46:
	;
	if v50 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v367 = v73
	goto L25
L48:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v155 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v155)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v155)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 88, 4)))
	v163 = m.T0[v162].(func(*base.Module, int32, int32, int32) int32)(m, v154, v79, v23+int32(-8))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L12
	} else {
		goto L57
	}
L49:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 112, 4)))
	if v133 == int32(0) {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v65 == int32(0) {
		goto L47
	} else {
		goto L56
	}
L52:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 112, 8)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 108, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v137, base.I32_wrap_i64(v138), base.I32_wrap_i64(int64(base.Ui64(v138)>>(uint(int64(32))%64))), v50, v49, int32(0))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L12
	} else {
		goto L53
	}
L53:
	;
	if v146 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L54
	}
L54:
	;
	if v65 != 0 {
		goto L48
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v377 = v61
	v381 = v78
	v382 = v64
	v383 = v73
	goto L23
L56:
	;
	goto L48
L57:
	;
	if v163 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L58
	}
L58:
	;
	if l3 == int32(2) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v700 = int32(0)
	goto L4
L60:
	;
	goto L61
L61:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 204, 4)))
	m.T0[v171].(func(*base.Module, int32, int32))(m, v23+int32(-8), l0)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L12
	} else {
		goto L62
	}
L62:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v175 = m.G1
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(372))), 0, 4)))
	goto L63
L63:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 7180, 4)))
	switch v181 - int32(1) {
	case 0, 1:
		v205 = int32(8718569)
		goto L65
	case 2:
		goto L86
	case 3, 4:
		goto L84
	case 5:
		goto L83
	case 6:
		goto L85
	case 7:
		goto L82
	case 8:
		goto L81
	case 9:
		goto L80
	case 10:
		goto L79
	case 11:
		goto L76
	case 12:
		goto L77
	case 13:
		goto L78
	case 14:
		goto L75
	case 15:
		goto L74
	case 16:
		goto L73
	case 17:
		goto L72
	case 18:
		goto L71
	case 19:
		goto L70
	case 20:
		goto L69
	case 21:
		goto L68
	case 22:
		goto L67
	default:
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = v174
	v210 = int32(0)
	F_my_error(m, int32(1052), v210, v23+int32(-16))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L12
	} else {
		goto L87
	}
L65:
	;
	v207 = v205
	goto L64
L66:
	;
	v205 = int32(8749734)
	goto L65
L67:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 7176, 4)))
	v207 = v203
	goto L64
L68:
	;
	v207 = int32(8795219)
	goto L64
L69:
	;
	v207 = int32(8749520)
	goto L64
L70:
	;
	v207 = int32(8750901)
	goto L64
L71:
	;
	v207 = int32(8775622)
	goto L64
L72:
	;
	v207 = int32(8719777)
	goto L64
L73:
	;
	v207 = int32(8767337)
	goto L64
L74:
	;
	v207 = int32(8719717)
	goto L64
L75:
	;
	v207 = int32(8777529)
	goto L64
L76:
	;
	v207 = int32(8736707)
	goto L64
L77:
	;
	v207 = int32(8774536)
	goto L64
L78:
	;
	v207 = int32(8767967)
	goto L64
L79:
	;
	v207 = int32(8748103)
	goto L64
L80:
	;
	v207 = int32(8729636)
	goto L64
L81:
	;
	v207 = int32(8775945)
	goto L64
L82:
	;
	v207 = int32(8754997)
	goto L64
L83:
	;
	v207 = int32(8757800)
	goto L64
L84:
	;
	v207 = int32(8719786)
	goto L64
L85:
	;
	v207 = int32(8730592)
	goto L64
L86:
	;
	v207 = int32(8781017)
	goto L64
L87:
	;
	v700 = v210
	goto L4
L88:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 8)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v232), base.I32_wrap_i64(int64(base.Ui64(v232)>>(uint(int64(32))%64))), v46, v52, int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L12
	} else {
		goto L89
	}
L89:
	;
	if v241 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v61 == int32(0) {
		goto L26
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v229 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L125
	}
L93:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v248 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v248)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v248)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 88, 4)))
	v256 = m.T0[v255].(func(*base.Module, int32, int32, int32) int32)(m, v247, v79, v23+int32(-8))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	if v256 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L95
	}
L95:
	;
	if l3 == int32(2) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v700 = int32(0)
	goto L4
L97:
	;
	goto L98
L98:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 204, 4)))
	m.T0[v264].(func(*base.Module, int32, int32))(m, v23+int32(-8), l0)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L12
	} else {
		goto L99
	}
L99:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v268 = m.G1
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(372))), 0, 4)))
	goto L100
L100:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 7180, 4)))
	switch v274 - int32(1) {
	case 0, 1:
		v298 = int32(8718569)
		goto L102
	case 2:
		goto L123
	case 3, 4:
		goto L121
	case 5:
		goto L120
	case 6:
		goto L122
	case 7:
		goto L119
	case 8:
		goto L118
	case 9:
		goto L117
	case 10:
		goto L116
	case 11:
		goto L113
	case 12:
		goto L114
	case 13:
		goto L115
	case 14:
		goto L112
	case 15:
		goto L111
	case 16:
		goto L110
	case 17:
		goto L109
	case 18:
		goto L108
	case 19:
		goto L107
	case 20:
		goto L106
	case 21:
		goto L105
	case 22:
		goto L104
	default:
		goto L103
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4))) = v300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v267
	v303 = int32(0)
	F_my_error(m, int32(1052), v303, v23+int32(-32))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L12
	} else {
		goto L124
	}
L102:
	;
	v300 = v298
	goto L101
L103:
	;
	v298 = int32(8749734)
	goto L102
L104:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 7176, 4)))
	v300 = v296
	goto L101
L105:
	;
	v300 = int32(8795219)
	goto L101
L106:
	;
	v300 = int32(8749520)
	goto L101
L107:
	;
	v300 = int32(8750901)
	goto L101
L108:
	;
	v300 = int32(8775622)
	goto L101
L109:
	;
	v300 = int32(8719777)
	goto L101
L110:
	;
	v300 = int32(8767337)
	goto L101
L111:
	;
	v300 = int32(8719717)
	goto L101
L112:
	;
	v300 = int32(8777529)
	goto L101
L113:
	;
	v300 = int32(8736707)
	goto L101
L114:
	;
	v300 = int32(8774536)
	goto L101
L115:
	;
	v300 = int32(8767967)
	goto L101
L116:
	;
	v300 = int32(8748103)
	goto L101
L117:
	;
	v300 = int32(8729636)
	goto L101
L118:
	;
	v300 = int32(8775945)
	goto L101
L119:
	;
	v300 = int32(8754997)
	goto L101
L120:
	;
	v300 = int32(8757800)
	goto L101
L121:
	;
	v300 = int32(8719786)
	goto L101
L122:
	;
	v300 = int32(8730592)
	goto L101
L123:
	;
	v300 = int32(8781017)
	goto L101
L124:
	;
	v700 = v303
	goto L4
L125:
	;
	if v65 == int32(0) {
		v367 = v73
		goto L25
	} else {
		goto L126
	}
L126:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v313 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v313)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v313)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 88, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32, int32, int32) int32)(m, v312, v79, v23+int32(-8))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L12
	} else {
		goto L127
	}
L127:
	;
	if v321 != 0 {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L128
	}
L128:
	;
	v367 = int32(1)
	goto L25
L129:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v324 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v348 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v348)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v348)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 88, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32, int32, int32) int32)(m, l0, v79, v23+int32(-8))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L12
	} else {
		goto L135
	}
L131:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 4)))
	if v327 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 52, 8)))
	v333 = int64(32)
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v331), base.I32_wrap_i64(int64(base.Ui64(v331)>>(uint(v333)%64))), base.I32_wrap_i64(v336), base.I32_wrap_i64(int64(base.Ui64(v336)>>(uint(v333)%64))), int32(0))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L12
	} else {
		goto L133
	}
L133:
	;
	if v345 != 0 {
		goto L130
	} else {
		goto L134
	}
L134:
	;
	v581 = v64
	v593 = v78
	goto L7
L135:
	;
	if v356 == int32(0) {
		v368 = v61
		v371 = v65
		v372 = v71
		v373 = v73
		goto L24
	} else {
		goto L136
	}
L136:
	;
	v604 = v78
	v607 = v64
	goto L6
L137:
	;
	v363 = int32(4)
	goto L139
L138:
	;
	v363 = int32(3)
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v363
	v368 = v78
	v371 = v65
	v372 = v71
	v373 = v73
	goto L24
L140:
	;
	v377 = v368
	v381 = v371
	v382 = v372
	v383 = v373
	goto L23
L141:
	;
	if v383 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	if l3 == int32(2) {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	if v381 == int32(0) {
		goto L5
	} else {
		goto L174
	}
L145:
	;
	v700 = int32(0)
	goto L4
L146:
	;
	goto L147
L147:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 204, 4)))
	m.T0[v390].(func(*base.Module, int32, int32))(m, v23+int32(-8), l0)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L12
	} else {
		goto L148
	}
L148:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v394 = m.G1
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+int32(372))), 0, 4)))
	goto L149
L149:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 7180, 4)))
	switch v400 - int32(1) {
	case 0, 1:
		v424 = int32(8718569)
		goto L151
	case 2:
		goto L172
	case 3, 4:
		goto L170
	case 5:
		goto L169
	case 6:
		goto L171
	case 7:
		goto L168
	case 8:
		goto L167
	case 9:
		goto L166
	case 10:
		goto L165
	case 11:
		goto L162
	case 12:
		goto L163
	case 13:
		goto L164
	case 14:
		goto L161
	case 15:
		goto L160
	case 16:
		goto L159
	case 17:
		goto L158
	case 18:
		goto L157
	case 19:
		goto L156
	case 20:
		goto L155
	case 21:
		goto L154
	case 22:
		goto L153
	default:
		goto L152
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v393
	v429 = int32(0)
	F_my_error(m, int32(1052), v429, v23+int32(-48))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L12
	} else {
		goto L173
	}
L151:
	;
	v426 = v424
	goto L150
L152:
	;
	v424 = int32(8749734)
	goto L151
L153:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 7176, 4)))
	v426 = v422
	goto L150
L154:
	;
	v426 = int32(8795219)
	goto L150
L155:
	;
	v426 = int32(8749520)
	goto L150
L156:
	;
	v426 = int32(8750901)
	goto L150
L157:
	;
	v426 = int32(8775622)
	goto L150
L158:
	;
	v426 = int32(8719777)
	goto L150
L159:
	;
	v426 = int32(8767337)
	goto L150
L160:
	;
	v426 = int32(8719717)
	goto L150
L161:
	;
	v426 = int32(8777529)
	goto L150
L162:
	;
	v426 = int32(8736707)
	goto L150
L163:
	;
	v426 = int32(8774536)
	goto L150
L164:
	;
	v426 = int32(8767967)
	goto L150
L165:
	;
	v426 = int32(8748103)
	goto L150
L166:
	;
	v426 = int32(8729636)
	goto L150
L167:
	;
	v426 = int32(8775945)
	goto L150
L168:
	;
	v426 = int32(8754997)
	goto L150
L169:
	;
	v426 = int32(8757800)
	goto L150
L170:
	;
	v426 = int32(8719786)
	goto L150
L171:
	;
	v426 = int32(8730592)
	goto L150
L172:
	;
	v426 = int32(8781017)
	goto L150
L173:
	;
	v700 = v429
	goto L4
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v382
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2)
	v700 = v381
	goto L4
L175:
	;
	v445 = l1
	v454 = int32(0)
	goto L176
L176:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4, 4)))
	v468 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v468)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 88, 4)))
	v476 = m.T0[v475].(func(*base.Module, int32, int32, int32) int32)(m, l0, v467, v23+int32(-8))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L12
	} else {
		goto L178
	}
L177:
	;
	goto L5
L178:
	;
	if v476 != 0 {
		v546 = v466
		v555 = v454
		goto L9
	} else {
		goto L179
	}
L179:
	;
	v479 = v454 + int32(1)
	if v30 != v479 {
		v445 = v466
		v454 = v479
		goto L176
	} else {
		goto L180
	}
L180:
	;
	goto L177
L181:
	;
	v483 = l1
	v492 = int32(0)
	goto L182
L182:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 4, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v506 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L5
L184:
	;
	v532 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 58, 1))) = uint8(v532)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 2))) = uint16(v532)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 88, 4)))
	v540 = m.T0[v539].(func(*base.Module, int32, int32, int32) int32)(m, l0, v505, v23+int32(-8))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L12
	} else {
		goto L189
	}
L185:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 52, 4)))
	if v509 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 52, 8)))
	v515 = int64(32)
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 4, 4)))
	v527 = m.T0[v526].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v513), base.I32_wrap_i64(int64(base.Ui64(v513)>>(uint(v515)%64))), base.I32_wrap_i64(v518), base.I32_wrap_i64(int64(base.Ui64(v518)>>(uint(v515)%64))), int32(0))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L12
	} else {
		goto L187
	}
L187:
	;
	if v527 == int32(0) {
		goto L8
	} else {
		goto L188
	}
L188:
	;
	goto L184
L189:
	;
	if v540 != 0 {
		v546 = v504
		v555 = v492
		goto L9
	} else {
		goto L190
	}
L190:
	;
	v543 = v492 + int32(1)
	if v30 != v543 {
		v483 = v504
		v492 = v543
		goto L182
	} else {
		goto L191
	}
L191:
	;
	goto L183
L192:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561972, 0, 4)))
	v700 = v692
	goto L4
L193:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 204, 4)))
	m.T0[v648].(func(*base.Module, int32, int32))(m, v23+int32(-8), l0)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L12
	} else {
		goto L194
	}
L194:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v652 = m.G1
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+int32(372))), 0, 4)))
	goto L195
L195:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 7180, 4)))
	switch v658 - int32(1) {
	case 0, 1:
		v682 = int32(8718569)
		goto L197
	case 2:
		goto L218
	case 3, 4:
		goto L216
	case 5:
		goto L215
	case 6:
		goto L217
	case 7:
		goto L214
	case 8:
		goto L213
	case 9:
		goto L212
	case 10:
		goto L211
	case 11:
		goto L208
	case 12:
		goto L209
	case 13:
		goto L210
	case 14:
		goto L207
	case 15:
		goto L206
	case 16:
		goto L205
	case 17:
		goto L204
	case 18:
		goto L203
	case 19:
		goto L202
	case 20:
		goto L201
	case 21:
		goto L200
	case 22:
		goto L199
	default:
		goto L198
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v684
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v651
	F_my_error(m, int32(1054), int32(0), v25)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L12
	} else {
		goto L219
	}
L197:
	;
	v684 = v682
	goto L196
L198:
	;
	v682 = int32(8749734)
	goto L197
L199:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 7176, 4)))
	v684 = v680
	goto L196
L200:
	;
	v684 = int32(8795219)
	goto L196
L201:
	;
	v684 = int32(8749520)
	goto L196
L202:
	;
	v684 = int32(8750901)
	goto L196
L203:
	;
	v684 = int32(8775622)
	goto L196
L204:
	;
	v684 = int32(8719777)
	goto L196
L205:
	;
	v684 = int32(8767337)
	goto L196
L206:
	;
	v684 = int32(8719717)
	goto L196
L207:
	;
	v684 = int32(8777529)
	goto L196
L208:
	;
	v684 = int32(8736707)
	goto L196
L209:
	;
	v684 = int32(8774536)
	goto L196
L210:
	;
	v684 = int32(8767967)
	goto L196
L211:
	;
	v684 = int32(8748103)
	goto L196
L212:
	;
	v684 = int32(8729636)
	goto L196
L213:
	;
	v684 = int32(8775945)
	goto L196
L214:
	;
	v684 = int32(8754997)
	goto L196
L215:
	;
	v684 = int32(8757800)
	goto L196
L216:
	;
	v684 = int32(8719786)
	goto L196
L217:
	;
	v684 = int32(8730592)
	goto L196
L218:
	;
	v684 = int32(8781017)
	goto L196
L219:
	;
	v700 = v644
	goto L4
}
func F__Z17general_log_printP3THD19enum_server_commandPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(1040)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466660, 0, 4)))
	if v11 == int32(0) {
		m.G0 = v8 + int32(1040)
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398012, 0, 4)))
		if int32(base.Ui32(v15)>>(uint(l1)%32))&int32(1) == int32(0) {
			m.G0 = v8 + int32(1040)
			return
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1905, 1))))
			if v21&int32(4) != 0 {
				m.G0 = v8 + int32(1040)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
				if l2 != 0 {
					v30 = F_my_vsnprintf(m, v8+int32(16), int32(1024), l2, l3)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						v35 = v30
						F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm(m, l0, l1, v8+int32(16), v35)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return
						} else {
							m.G0 = v8 + int32(1040)
							return
						}
					}
				} else {
					v32 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v32)
					v35 = v32
					F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm(m, l0, l1, v8+int32(16), v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						m.G0 = v8 + int32(1040)
						return
					}
				}
			}
		}
	}
}
func F__Z17maria_show_statusP10handlertonP3THDPFbS2_PKcmS4_mS4_mE12ha_stat_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int64
	_ = v208
	var v212 int32
	_ = v212
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	v14 = m.G0
	v16 = v14 - int32(1312)
	m.G0 = v16
	if l3 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(1312)
	return int32(0)
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(2))%32))), 27460256, 4)))
	v27 = int32(27395174)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v32 = v28*int32(1048800) + int32(20053408)
	v33 = F___pthread_mutex_lock(m, v32)
	mBase = m.M
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v35 != v28 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v61 = int32(27395484)
	v62 = F___pthread_mutex_lock(m, v61)
	mBase = m.M
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395476, 0, 4)))
	v66 = F___pthread_mutex_unlock(m, v61)
	mBase = m.M
	v68 = F_translog_first_file(m, v55, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v38 = v32
	goto L7
L5:
	;
	goto L6
L6:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v60 = F___pthread_mutex_unlock(m, v57+int32(1048704))
	mBase = m.M
	goto L3
L7:
	;
	v40 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	v41 = int32(27395174)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v46 = v42*int32(1048800) + int32(20053408)
	v47 = F___pthread_mutex_lock(m, v46)
	mBase = m.M
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v42 != v49 {
		v38 = v46
		goto L7
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1304, 8))) = int64(31093567915781749)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8625341, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1299, 4))) = v75
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8625338, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1296, 4))) = v78
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8655803, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1292, 1))) = uint8(v81)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8655799, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1288, 4))) = v84
	if v68 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8456299, 0, 4)))
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8456292, 0, 8)))
	v212 = v68
	goto L37
L13:
	;
	v88 = base.I32_wrap_i64(int64(base.Ui64(v55) >> (uint(int64(32)) % 64)))
	if base.Ui32(v88) < base.Ui32(v68) {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8524261, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))) = uint16(v191)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8524257, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v203 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v196, v197, int32(8953159), int32(0), v16-int32(-64), int32(5))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L10
	} else {
		goto L36
	}
L16:
	;
	if v64 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8456299, 0, 4)))
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8456292, 0, 8)))
	v99 = v68
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 615, 4))) = v93
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 608, 8))) = v95
	v112 = v16 + int32(768)
	v114 = m.G0
	v115 = int32(32)
	v116 = v114 - v115
	m.G0 = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = int32(0)
	v123 = F_strxmov(m, v112, int32(19004116), v116)
	mBase = m.M
	v125 = v116 + int32(21)
	v127 = F_int10_to_str(m, v99, v125, int32(10))
	mBase = m.M
	v134 = F_strcpy(m, v123+(v116-v127)+int32(22), v125)
	mBase = m.M
	m.G0 = v116 + v115
	goto L21
L19:
	;
	goto L1
L20:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v185 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v181, v182, v16-int32(-64), v180, v178, v177)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L10
	} else {
		goto L34
	}
L21:
	;
	v141 = F_my_stat(m, v112, v16+int32(624), int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	if v141 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v112
	v155 = F_my_snprintf(m, v16-int32(-64), int32(532), int32(8512402), v16+int32(32))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L10
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v112
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8))) = v157
	v162 = base.B2i32(base.Ui32(v99) < base.Ui32(v64))
	if base.Ui32(v99) < base.Ui32(v64) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v177 = int32(10)
	v178 = v16 + int32(608)
	v180 = v155
	goto L20
L27:
	;
	v163 = int32(4)
	goto L29
L28:
	;
	v163 = int32(6)
	goto L29
L29:
	;
	if base.Ui32(v99) < base.Ui32(v64) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v168 = v16 + int32(1288)
	goto L32
L31:
	;
	v168 = v16 + int32(1296)
	goto L32
L32:
	;
	v175 = F_my_snprintf(m, v16-int32(-64), int32(532), int32(8512385), v16+int32(48))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L10
	} else {
		goto L33
	}
L33:
	;
	v177 = v163
	v178 = v168
	v180 = v175
	goto L20
L34:
	;
	v188 = v99 + int32(1)
	if base.Ui32(v188) <= base.Ui32(v88) {
		v99 = v188
		goto L18
	} else {
		goto L35
	}
L35:
	;
	goto L19
L36:
	;
	goto L1
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 615, 4))) = v206
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 608, 8))) = v208
	v225 = v16 + int32(768)
	v227 = m.G0
	v228 = int32(32)
	v229 = v227 - v228
	m.G0 = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4))) = int32(0)
	v236 = F_strxmov(m, v225, int32(19004116), v229)
	mBase = m.M
	v238 = v229 + int32(21)
	v240 = F_int10_to_str(m, v212, v238, int32(10))
	mBase = m.M
	v247 = F_strcpy(m, v236+(v229-v240)+int32(22), v238)
	mBase = m.M
	m.G0 = v229 + v228
	goto L40
L38:
	;
	goto L1
L39:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v288 = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v284, v285, v16-int32(-64), v283, v281, v280)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L10
	} else {
		goto L47
	}
L40:
	;
	v254 = F_my_stat(m, v225, v16+int32(624), int32(0))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L10
	} else {
		goto L41
	}
L41:
	;
	if v254 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 48, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v225
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v256
	v268 = F_my_snprintf(m, v16-int32(-64), int32(532), int32(8512385), v16+int32(16))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L10
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v225
	v278 = F_my_snprintf(m, v16-int32(-64), int32(532), int32(8512402), v16)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L10
	} else {
		goto L46
	}
L45:
	;
	v280 = int32(7)
	v281 = v16 + int32(1304)
	v283 = v268
	goto L39
L46:
	;
	v280 = int32(10)
	v281 = v16 + int32(608)
	v283 = v278
	goto L39
L47:
	;
	v291 = v212 + int32(1)
	if base.Ui32(v291) <= base.Ui32(v88) {
		v212 = v291
		goto L37
	} else {
		goto L48
	}
L48:
	;
	goto L38
}
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l2
	if l1 == v4 {
		v199 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v199
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v21 == int32(0) {
		v199 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = v4
	v29 = v4
	goto L4
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v24)), 0, 4)))
	if l2 == v39 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v199 = int32(0)
	goto L1
L6:
	;
	v45 = F__Z13get_lock_dataP3THDPP5TABLEjj(m, l0, v16+int32(12), int32(1), int32(2))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v190 = v28 + int32(1)
	if v21 != v190 {
		v28 = v190
		v29 = v29 + int32(4)
		goto L4
	} else {
		goto L34
	}
L9:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v70 = v68 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 456, 4)))
	v77 = (v68-v28)<<(uint(int32(2))%32) - int32(4)
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 40, 4)))
	m.T0[v63].(func(*base.Module, int32, int32, int32))(m, v60, v58, int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L11
	} else {
		goto L18
	}
L11:
	;
	return int32(0)
L12:
	;
	if v45 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v58 = int32(1037)
	goto L10
L14:
	;
	goto L15
L15:
	;
	v52 = int32(0)
	v54 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m, l0, v45, v52)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v54 == int32(0) {
		v67 = v52
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v58 = v54
	goto L10
L18:
	;
	v67 = v58
	goto L9
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v79 = v78 + v29
	base.MemoryCopy(m, v79, v79+int32(4), v77)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 456, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 452, 4)))
	v87 = v85 + v86
	v90 = (v84 - v87) << (uint(int32(2)) % 32)
	if v90 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v92 = int32(2)
	base.MemoryCopy(m, v91+v86<<(uint(v92)%32), v91+v87<<(uint(v92)%32), v90)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v70) <= base.Ui32(v28) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v184 - v72
	v199 = v67
	goto L1
L26:
	;
	v101 = v28 - v68
	if v101&int32(1) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v29)), 0, 4)))
	v111 = int32(448)
	v112, v112__h = base.Simd_p_v128_load64_zero(m, v110, v111)
	v114 = int32(1)
	v118 = int32(0)
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(0x1, 0x0, v114, v72)
	__sv1, __sv1__h = base.Simd_p_i32x4_sub(v112, v112__h, __sv2, __sv2__h)
	base.Simd_p_v128_store64_lane(m, v110, v111, v118, __sv1, __sv1__h)
	v122 = v28 + v114
	goto L29
L28:
	;
	v122 = v28
	goto L29
L29:
	;
	if v101+int32(2) == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v130, v130__h = base.Simd_p_i32x4_replace_lane(0x1, 0x0, int32(1), v72)
	v137 = v122 ^ int32(-1) + v68
	v138 = v122 << (uint(int32(2)) % 32)
	goto L31
L31:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v138)), 0, 4)))
	v150 = int32(448)
	v151, v151__h = base.Simd_p_v128_load64_zero(m, v149, v150)
	v154 = int32(0)
	__sv3, __sv3__h = base.Simd_p_i32x4_sub(v151, v151__h, v130, v130__h)
	base.Simd_p_v128_store64_lane(m, v149, v150, v154, __sv3, __sv3__h)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v138+int32(4))), 0, 4)))
	v162, v162__h = base.Simd_p_v128_load64_zero(m, v160, v150)
	__sv4, __sv4__h = base.Simd_p_i32x4_sub(v162, v162__h, v130, v130__h)
	base.Simd_p_v128_store64_lane(m, v160, v150, v154, __sv4, __sv4__h)
	v170 = v137 - int32(2)
	if v170 != 0 {
		v137 = v170
		v138 = v138 + int32(8)
		goto L31
	} else {
		goto L33
	}
L32:
	;
	goto L25
L33:
	;
	goto L32
L34:
	;
	goto L5
}
func F__Z17proc_analyse_initP3THDP8st_orderP13select_resultR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 float64
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 float64
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 float64
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v286 int64
	_ = v286
	var v288, v288__h uint64
	_, _ = v288, v288__h
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v363, v363__h uint64
	_, _ = v363, v363__h
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int64
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v470, v470__h uint64
	_, _ = v470, v470__h
	var v475 int32
	_ = v475
	var v489 int32
	_ = v489
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int64
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v524, v524__h uint64
	_, _ = v524, v524__h
	var v529 int32
	_ = v529
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int64
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v562, v562__h uint64
	_, _ = v562, v562__h
	var v567 int32
	_ = v567
	var v579 int32
	_ = v579
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int64
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	v8, v8__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	v20 = F__Znwm(m, int32(120))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16829568)
	v33 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4))) = v24
	v37 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 8))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 8))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4))) = v33
	v44 = v20 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v20 + int32(76)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v49 == v24 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	m.G0 = v14 + int32(16)
	return v635
L4:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 4, 4)))
	m.T0[v627].(func(*base.Module, int32))(m, v20)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L1
	} else {
		goto L152
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v18
	F_my_error(m, v610, int32(0), v14)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L1
	} else {
		goto L151
	}
L6:
	;
	v610 = int32(1108)
	goto L5
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v202 = F_alloc_root(m, v198, v199<<(uint(int32(2))%32))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L1
	} else {
		goto L55
	}
L8:
	;
	v196 = int32(8192)
	goto L7
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 4))) = int32(256)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 68, 2))))
	v58 = v56 & int32(4)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v59 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v58 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v58 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v55, l0, v54)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	v67 = v55
	goto L17
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 92, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v67)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	if v64 != 0 {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v67 = v66
	goto L17
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 52, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v74 != int32(2) {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 248, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if v81 == int32(0) {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32) float64)(m, v85)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if base.F64_lt(v88, float64(0)) != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 132, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int64)(m, v93)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 4))) = uint32(v96)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v101 != 0 {
		v610 = int32(1107)
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 68, 1))))
	if v104&int32(4) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v103, l0, v102)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	v114 = v103
	goto L31
L31:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 92, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, v114)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L1
	} else {
		goto L34
	}
L32:
	;
	if v111 != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v114 = v113
	goto L31
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v117)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	if v121 != int32(2) {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 248, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v125)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v128 == int32(0) {
		goto L6
	} else {
		goto L38
	}
L38:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 128, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32) float64)(m, v133)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if base.F64_lt(v136, float64(0)) != 0 {
		v610 = int32(1108)
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 132, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32) int64)(m, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v196 = base.I32_wrap_i64(v144)
	goto L7
L42:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 44, 4)))
	v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, v55, l0, v54)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L45
	}
L43:
	;
	v154 = v55
	goto L44
L44:
	;
	v155 = int32(1108)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 92, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L47
	}
L45:
	;
	if v151 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v154 = v153
	goto L44
L47:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 52, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32) int32)(m, v158)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	if v162 != int32(2) {
		v610 = v155
		goto L5
	} else {
		goto L49
	}
L49:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 248, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32) int32)(m, v166)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	if v169 == int32(0) {
		v610 = v155
		goto L5
	} else {
		goto L51
	}
L51:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 128, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) float64)(m, v173)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	if base.F64_lt(v176, float64(0)) != 0 {
		v610 = v155
		goto L5
	} else {
		goto L53
	}
L53:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 132, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32) int64)(m, v181)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 4))) = uint32(v184)
	goto L8
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = v202
	if v202 == int32(0) {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v207
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v209
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v207 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v212 = v211
	goto L59
L58:
	;
	v212 = v44
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = v202 + v207<<(uint(int32(2))%32)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	if v218 == int32(0) {
		v635 = v20
		goto L3
	} else {
		goto L60
	}
L60:
	;
	v221 = v202
	v223 = v218
	v226 = v209
	goto L61
L61:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 92, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32) int32)(m, v223)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L1
	} else {
		goto L70
	}
L62:
	;
	v635 = v20
	goto L3
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v595
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 4, 4)))
	if v601 != 0 {
		v221 = v221 + int32(4)
		v223 = v601
		v226 = v600
		goto L61
	} else {
		goto L150
	}
L64:
	;
	if v260 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L65:
	;
	goto L128
L66:
	;
	goto L114
L67:
	;
	goto L99
L68:
	;
	goto L83
L69:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 112, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32) int32)(m, v223)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L1
	} else {
		goto L72
	}
L70:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 52, 4)))
	v238 = m.T0[v237].(func(*base.Module, int32) int32)(m, v234)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	switch v238 {
	case 0:
		goto L68
	case 1:
		goto L66
	case 2:
		goto L69
	default:
		goto L4
	case 4:
		goto L67
	}
L72:
	;
	if v242 != 0 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 152, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 240, 4)))
	v247 = m.T0[v246].(func(*base.Module, int32) int32)(m, v244)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L1
	} else {
		goto L74
	}
L74:
	;
	if v247 != int32(8) {
		goto L65
	} else {
		goto L75
	}
L75:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 152, 4)))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 139, 1))))
	if v252 != int32(1) {
		goto L65
	} else {
		goto L76
	}
L76:
	;
	goto L77
L77:
	;
	v255 = m.G1
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(372))), 0, 4)))
	goto L80
L79:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L1
	} else {
		goto L82
	}
L80:
	;
	v260 = F_thd_alloc(m, v258, int32(416))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	goto L64
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	v268 = m.G1
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(372))), 0, 4)))
	goto L86
L84:
	;
	if v273 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L1
	} else {
		goto L88
	}
L86:
	;
	v273 = F_thd_alloc(m, v271, int32(504))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	goto L84
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v595 = int32(0)
	goto L63
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(16829156)
	v286 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 20, 8))) = v286
	v288, v288__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v273, int32(4), v288, v288__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 380, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 376, 4))) = v223
	v293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 32, 1))) = uint8(v293)
	v295 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 28, 4))) = v295
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 392, 8))) = v286
	v299 = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 388, 4))) = v299
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 398, 8))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 416, 8))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 412, 4))) = v299
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 422, 8))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 439, 4))) = v293
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 432, 8))) = v286
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 384, 4))) = v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 408, 4))) = v314
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 443, 1))) = uint8(v295)
	goto L92
L92:
	;
	v321 = int32(0)
	F_init_tree(m, v273+int32(36), v321, v321, int32(24), int32(11269), int32(11270), v321, int32(65536))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v330 = int32(m.ExcTag)
	v331 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN6StringD2Ev(m, v273+int32(408))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L1
	} else {
		goto L96
	}
L95:
	;
	v595 = v273
	goto L63
L96:
	;
	F__ZN6StringD2Ev(m, v273+int32(384))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L1
	} else {
		goto L97
	}
L97:
	;
	v342 = F__ZN10field_infoD2Ev(m, v273)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L1
	} else {
		goto L98
	}
L98:
	;
	{
		m.ExcTag = uint32(v330)
		m.ExcVals[0] = uint64(v331)
		m.ExcPending = 1
	}
	goto L1
L99:
	;
	v345 = m.G1
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+int32(372))), 0, 4)))
	goto L102
L100:
	;
	if v350 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L1
	} else {
		goto L104
	}
L102:
	;
	v350 = F_thd_alloc(m, v348, int32(728))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	goto L100
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v595 = int32(0)
	goto L63
L106:
	;
	goto L107
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 20, 8))) = int64(0)
	v363, v363__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v350, int32(4), v363, v363__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 380, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 376, 4))) = v223
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 32, 1))) = uint8(v368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 28, 4))) = int32(1)
	v372 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 672, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 616, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 560, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 504, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 448, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 392, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = int32(16829256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 680, 4))) = v350 + int32(684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 624, 4))) = v350 + int32(628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 568, 4))) = v350 + int32(572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 512, 4))) = v350 + int32(516)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 456, 4))) = v350 + int32(460)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 400, 4))) = v350 + int32(404)
	goto L108
L108:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 2))))
	v405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 2))))
	v407 = v404 - v405
	v408 = int32(9)
	v409 = base.I32_div_s(v407, v408)
	v410 = int32(-36)
	v412 = int32(2)
	v415 = int32(16037232)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409*v410+v407<<(uint(v412)%32)+v415)), 0, 4)))
	v419 = base.I32_div_u_s(v405, v408)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419*v410+v405<<(uint(v412)%32)+v415)), 0, 4)))
	v432 = v417 + (v409+v419)<<(uint(v412)%32) + v431
	goto L111
L110:
	;
	v445 = int32(m.ExcTag)
	v446 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v449 = F__ZN10field_infoD2Ev(m, v350)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L1
	} else {
		goto L113
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 724, 4))) = v432
	v436 = int32(0)
	F_init_tree(m, v350+int32(36), v436, v436, v432, int32(11271), v436, v350+int32(724), int32(65536))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v595 = v350
	goto L63
L113:
	;
	{
		m.ExcTag = uint32(v445)
		m.ExcVals[0] = uint64(v446)
		m.ExcPending = 1
	}
	goto L1
L114:
	;
	v452 = m.G1
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(372))), 0, 4)))
	goto L117
L115:
	;
	if v457 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L116:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L1
	} else {
		goto L119
	}
L117:
	;
	v457 = F_thd_alloc(m, v455, int32(424))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	goto L115
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	v595 = int32(0)
	goto L63
L121:
	;
	goto L122
L122:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 20, 8))) = int64(0)
	v470, v470__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v457, int32(4), v470, v470__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 380, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 376, 4))) = v223
	v475 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 32, 1))) = uint8(v475)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 28, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = int32(16829332)
	base.Simd_p_v128_store(m, v457, int32(384), v8, v8__h)
	base.Simd_p_v128_store(m, v457, int32(400), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 416, 4))) = v475
	goto L123
L123:
	;
	v489 = int32(0)
	F_init_tree(m, v457+int32(36), v489, v489, int32(8), int32(11272), v489, v489, int32(65536))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v498 = int32(m.ExcTag)
	v499 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v502 = F__ZN10field_infoD2Ev(m, v457)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L1
	} else {
		goto L127
	}
L126:
	;
	v595 = v457
	goto L63
L127:
	;
	{
		m.ExcTag = uint32(v498)
		m.ExcVals[0] = uint64(v499)
		m.ExcPending = 1
	}
	goto L1
L128:
	;
	v506 = m.G1
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(372))), 0, 4)))
	goto L131
L129:
	;
	if v511 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L130:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L1
	} else {
		goto L133
	}
L131:
	;
	v511 = F_thd_alloc(m, v509, int32(416))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	goto L129
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	v595 = int32(0)
	goto L63
L135:
	;
	goto L136
L136:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 20, 8))) = int64(0)
	v524, v524__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v511, int32(4), v524, v524__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 380, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 376, 4))) = v223
	v529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 32, 1))) = uint8(v529)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 28, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = int32(16829408)
	base.Simd_p_v128_store(m, v511, int32(384), v8, v8__h)
	base.Simd_p_v128_store(m, v511, int32(400), v8, v8__h)
	goto L137
L137:
	;
	v541 = int32(0)
	F_init_tree(m, v511+int32(36), v541, v541, int32(8), int32(11273), v541, v541, int32(65536))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v550 = int32(m.ExcTag)
	v551 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v554 = F__ZN10field_infoD2Ev(m, v511)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L1
	} else {
		goto L141
	}
L140:
	;
	v595 = v511
	goto L63
L141:
	;
	{
		m.ExcTag = uint32(v550)
		m.ExcVals[0] = uint64(v551)
		m.ExcPending = 1
	}
	goto L1
L142:
	;
	v595 = int32(0)
	goto L63
L143:
	;
	goto L144
L144:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 8))) = int64(0)
	v562, v562__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v260, int32(4), v562, v562__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 380, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 376, 4))) = v223
	v567 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 32, 1))) = uint8(v567)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 28, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = int32(16829488)
	base.Simd_p_v128_store(m, v260, int32(384), v8, v8__h)
	base.Simd_p_v128_store(m, v260, int32(400), v8, v8__h)
	goto L145
L145:
	;
	v579 = int32(0)
	F_init_tree(m, v260+int32(36), v579, v579, int32(8), int32(11274), v579, v579, int32(65536))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v595 = v260
	goto L63
L147:
	;
	v588 = int32(m.ExcTag)
	v589 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v592 = F__ZN10field_infoD2Ev(m, v260)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L1
	} else {
		goto L149
	}
L148:
	;
	goto L146
L149:
	;
	{
		m.ExcTag = uint32(v588)
		m.ExcVals[0] = uint64(v589)
		m.ExcPending = 1
	}
	goto L1
L150:
	;
	goto L62
L151:
	;
	goto L4
L152:
	;
	v635 = int32(0)
	goto L3
}
func F__Z17row_build_row_refmP12dict_index_tPKhP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v161 int32
	_ = v161
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	v18 = m.G0
	v20 = v18 - int32(608)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 604, 4))) = int32(0)
	v24 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v34 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l0, v20, int32(base.Ui32(v26)>>(uint(int32(20))%32))&int32(1023), int32(-1), v20+int32(604))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(24))), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 92, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(28))), 0, 4)))
	v50 = int32(base.Ui32(v46)>>(uint(int32(10))%32)) & int32(1023)
	v51 = int32(20)
	v52 = v50 * v51
	v56 = (v52 + v51) & int32(65528)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(36))), 0, 4)))
	v60 = v56 + v59
	if base.Ui32(v41) < base.Ui32(v60) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v64 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, v52+int32(16))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v70 = v38
	v71 = v60
	v72 = v59
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(36))), 0, 4))) = v71
	v76 = int32(0)
	v77 = v70 + v72
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 6, 2))) = uint16(v76)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))) = uint16(v50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = v76
	v85 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v77 + v85
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 2))) = uint16(v50)
	if v50 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
	v70 = v64
	v71 = v68 + v56
	v72 = v68
	goto L5
L7:
	;
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v101 = v50
	v105 = v76
	v106 = int32(16)
	goto L11
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v111 = v110 + v106
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v105)), 0, 4)))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 1))))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v119 = v115 | v116&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v119
	v122 = v111 - int32(4)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v123
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 5, 2))))
	v130 = v119&int32(-16776961) | v127<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v130
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v137 = v130&int32(-117440513) | v134&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v137
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v137&int32(-939524097) | v141&int32(939524096)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 25, 1))))
	if v146&int32(16) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v161 = v101 - int32(1)
	if v161 != 0 {
		v101 = v161
		v105 = v105 + int32(12)
		v106 = v106 + int32(20)
		goto L11
	} else {
		goto L16
	}
L14:
	;
	if v115 != int32(14) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v123 | int32(2048)
	goto L13
L16:
	;
	goto L12
L17:
	;
	v180 = v76
	v185 = int32(8)
	v187 = v85
	goto L20
L18:
	;
	goto L19
L19:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 604, 4)))
	if v420 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L20:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v202 = v199 + v180*int32(12)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v207 = v205 & int32(1023)
	if v180 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	goto L19
L22:
	;
	switch v317 + int32(1) {
	case 0:
		goto L56
	case 1:
		v336 = v317
		goto L54
	default:
		goto L55
	}
L23:
	;
	goto L22
L24:
	;
	v317 = int32(-1)
	goto L23
L25:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v257&int32(16) != 0 {
		goto L40
	} else {
		goto L41
	}
L26:
	;
	if v207 == int32(0) {
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v207 == int32(0) {
		goto L24
	} else {
		goto L39
	}
L29:
	;
	v213 = v202 + int32(8)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
	if v215&int32(4096) == int32(0) {
		v255 = v213
		v256 = v214
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v222 = int32(0)
	v224 = v214
	goto L31
L31:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	if v220 == v228 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L24
L33:
	;
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(8))), 0, 2))))
	v234 = v232 & int32(4095)
	if v234 == int32(0) {
		v317 = v222
		goto L23
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v247 = v222 + int32(1)
	if v207 != v247 {
		v222 = v247
		v224 = v224 + int32(12)
		goto L31
	} else {
		goto L38
	}
L36:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
	if base.Ui32(v237&int32(4095)-int32(1)) < base.Ui32(v234) {
		v317 = v222
		goto L23
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	goto L32
L39:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v255 = v202 + int32(8)
	v256 = v253
	goto L25
L40:
	;
	if v207 == int32(1) {
		goto L24
	} else {
		goto L45
	}
L41:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	if v260 != v261 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v263 = int32(0)
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 2))))
	v266 = v264 & int32(4095)
	if v266 == v263 {
		v317 = v263
		goto L23
	} else {
		goto L43
	}
L43:
	;
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))))
	if base.Ui32(v269&int32(4095)-int32(1)) < base.Ui32(v266) {
		v317 = v263
		goto L23
	} else {
		goto L44
	}
L44:
	;
	goto L40
L45:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v283 = int32(1)
	v285 = v256 + int32(20)
	goto L46
L46:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285-int32(8))), 0, 4)))
	if v281 == v291 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L24
L48:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))))
	v295 = v293 & int32(4095)
	if v295 == int32(0) {
		v317 = v283
		goto L23
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v308 = v283 + int32(1)
	if v207 != v308 {
		v283 = v308
		v285 = v285 + int32(12)
		goto L46
	} else {
		goto L53
	}
L51:
	;
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))))
	if base.Ui32(v298&int32(4095)-int32(1)) < base.Ui32(v295) {
		v317 = v283
		goto L23
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	goto L47
L54:
	;
	v337 = v195 + v187
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(6)+v317<<(uint(int32(1))%32))), 0, 2))))
	v346 = v344 & int32(49152)
	if v346 == int32(32768) {
		v355 = int32(-1)
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(4)+v317<<(uint(int32(1))%32))), 0, 2))))
	v336 = v333 & int32(16383)
	goto L54
L56:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792926), int32(8701644), int32(1046))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v356 = l1 + v336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337-int32(16))), 0, 4))) = v356
	v359 = v337 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v355
	v362 = v337 - int32(12)
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	v365 = v363 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))) = uint8(v365)
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v185)), 0, 2))))
	v371 = v369 & int32(4095)
	if v371 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	if v346 == int32(49152) {
		v355 = int32(-2)
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v355 = v344&int32(16383) - v336
	goto L58
L61:
	;
	v401 = v180 + int32(1)
	if v50 != v401 {
		v180 = v401
		v185 = v185 + int32(12)
		v187 = v187 + int32(20)
		goto L20
	} else {
		goto L65
	}
L62:
	;
	if v355 == int32(-1) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337-int32(4))), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v382 = int32(7)
	v388 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v378, int32(base.Ui32(v379)>>(uint(int32(24))%32))&v382, int32(base.Ui32(v379)>>(uint(int32(27))%32))&v382, v371, v355, v356)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v388
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	v393 = v391 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))) = uint8(v393)
	goto L61
L65:
	;
	goto L21
L66:
	;
	m.G0 = v20 + int32(608)
	return v77
L67:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	if v423 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v430 = v423
	goto L69
L69:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v420, v430)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L66
L71:
	;
	if v443 != 0 {
		v430 = v443
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
}
func F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = F_my_stat(m, v15, v13+int32(32), int32(16))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return v159
L2:
	;
	return int32(0)
L3:
	;
	if v19 == int32(0) {
		v159 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 8)))
	if int64(2147483647) <= v25 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v28
	F_my_error(m, int32(1340), int32(0), v13)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L9
L8:
	;
	v159 = v4
	goto L1
L9:
	;
	v35 = F_alloc_root(m, l1, int32(20))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v35 == int32(0) {
		v159 = v4
		goto L1
	} else {
		goto L14
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v45)
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, v45, v47, v47__h)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
	v53 = F_alloc_root(m, l1, v50+int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v53 == int32(0) {
		v159 = v4
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = F_my_open(m, v57, int32(67108864), int32(16))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if v60 < int32(0) {
		v159 = v4
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4)))
	v66 = F_my_read(m, v60, v53, v64, int32(16))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	v69 = F_my_close(m, v60, int32(16))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if v66 == int32(-1) {
		v159 = v4
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v69 != 0 {
		v159 = v4
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v73 = v53 + v66
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v74)
	if base.Ui32(v66) < base.Ui32(int32(7)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l2 == int32(0) {
		v159 = v35
		goto L1
	} else {
		goto L36
	}
L24:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v78 != int32(84) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))))
	if v81 != int32(89) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 1))))
	if v84 != int32(80) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 3, 1))))
	if v87 != int32(69) {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 1))))
	if v90 != int32(61) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v53 + int32(5)
	v103 = int32(0)
	goto L30
L30:
	;
	v108 = v103 + int32(1)
	v111 = v53 + v103 + int32(5)
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if base.Ui32(v73) <= base.Ui32(v111) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v112 != int32(10) {
		goto L23
	} else {
		goto L35
	}
L32:
	;
	goto L31
L33:
	;
	if base.Ui32((v112-int32(65))&int32(255)) < base.Ui32(int32(26)) {
		v103 = v108
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v103
	v123 = v53 + v108
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(4))), 0, 1))) = uint8(v126)
	v128 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v123 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v73
	v159 = v35
	goto L1
L36:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v146
	v148 = int32(0)
	F_my_error(m, int32(1341), v148, v13+int32(16))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v159 = v148
	goto L1
}
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	goto L1
L1:
	;
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10465, 1))) = uint8(v15)
	goto L4
L3:
	;
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466628, 0, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = v18
	v23 = int32(27466632)
	goto L8
L6:
	;
	goto L7
L7:
	;
	m.G0 = v8 + int32(16)
	return
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, int32(1), l0, l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v30 != 0 {
		v22 = v30
		v23 = v23 + int32(4)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
func F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 556, 4)))
	v13 = l1
	goto L2
L1:
	;
	if l2 != 0 {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v8 == int32(5) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v16, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v19 == int32(0) {
		v13 = v15
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v54 = v19
	goto L1
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
	if v28 != int32(5) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v54 = int32(1)
	goto L1
L13:
	;
	v54 = int32(0)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v39 = v32
	v41 = int32(0)
	v42 = v33
	goto L16
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v42, l0)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	v54 = v48
	goto L1
L18:
	;
	v48 = v46 | v41
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		v39 = v49
		v41 = v48
		v42 = v50
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 132, 4)))
	F__Z20free_underlaid_joinsP3THDP13st_select_lex(m, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	return v54
L23:
	;
	goto L22
}
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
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
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v251 int64
	_ = v251
	var v255 int64
	_ = v255
	var v259 int64
	_ = v259
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v286 int64
	_ = v286
	var v290 int64
	_ = v290
	var v294 int64
	_ = v294
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v321 int64
	_ = v321
	var v325 int64
	_ = v325
	var v329 int64
	_ = v329
	var v334 int32
	_ = v334
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v365 int32
	_ = v365
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int64
	_ = v413
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v434 int32
	_ = v434
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v450 int64
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int64
	_ = v484
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v495 int64
	_ = v495
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v620 int32
	_ = v620
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(12))), 0, 4))) = l1 + int32(785)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 2))))
	v27 = v25 - int32(1)
	goto L1
L1:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 780, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	if v29 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v18 + int32(16)
	return v620
L3:
	;
	v620 = int32(0)
	goto L2
L4:
	;
	v33 = F_lf_pinbox_get_pins(m, int32(27751968))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v41 = int32(0)
	v44 = l2 & int32(1)
	goto L13
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4))) = v33
	if v33 == int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v599 = F___pthread_mutex_unlock(m, v503)
	mBase = m.M
	goto L3
L11:
	;
	if l2&int32(4) == int32(0) {
		v620 = v580
		goto L2
	} else {
		goto L155
	}
L12:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v534 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v533, int32(8), 4))), uint32(v534))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 700, 4)))
	if v537 != 0 {
		goto L135
	} else {
		goto L136
	}
L13:
	;
	goto L16
L15:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L7
	} else {
		goto L134
	}
L16:
	;
	goto L18
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v66 = F_lf_hash_search_using_hash_value(m, int32(27751948), v64, v28, v65, v27)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v66 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L15
L21:
	;
	goto L19
L22:
	;
	goto L25
L23:
	;
	v434 = v66
	goto L24
L24:
	;
	if base.B2i32(l3 == v41)|base.B2i32(v44 == v41) == int32(0) {
		goto L105
	} else {
		goto L106
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v27
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v86
	goto L27
L26:
	;
	v434 = v424
	goto L24
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v92 = F_lf_hash_insert(m, int32(27751948), v89, v18+int32(4))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v92 != int32(1) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L15
L30:
	;
	goto L28
L31:
	;
	if v92 == int32(-1) {
		goto L3
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L100
L34:
	;
	goto L35
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v101 = F_lf_hash_search_using_hash_value(m, int32(27751948), v99, v28, v100, v27)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v104 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v103, int32(8), 4))), uint32(v104))
	goto L39
L37:
	;
	goto L15
L38:
	;
	goto L36
L39:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v110 = m.G0
	v112 = v110 - int32(592)
	m.G0 = v112
	v119 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v112+int32(32), int32(511), v107, v108, int32(8953159), int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v365 != 0 {
		goto L77
	} else {
		goto L78
	}
L41:
	;
	goto L15
L42:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414880, 0, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v122, v112+int32(556), int32(4096), int32(8192), int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(24))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(20))), 0, 4))) = v119 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(16))), 0, 4))) = v112 + int32(544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v112 + int32(548)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v112 + int32(552)
	v155 = F_multi_alloc_root(m, v112+int32(556), v112)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	if v155 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	base.MemoryFill(m, v157, int32(0), int32(848))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 548, 4)))
	if v27 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v365 = v157
	goto L47
L47:
	;
	m.G0 = v112 + int32(592)
	goto L40
L48:
	;
	base.MemoryCopy(m, v161, v109, v27)
	goto L50
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 344, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 340, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 336, 4))) = v161
	v166 = F_strlen(m, v161)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 348, 4))) = v166
	v170 = v161 + v166 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 352, 4))) = v170
	v172 = F_strlen(m, v170)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 356, 4))) = v172
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 364, 4))) = v119
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 360, 4))) = v176
	v180 = F___stpcpy(m, v176, v112+int32(32))
	mBase = m.M
	goto L51
L51:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 372, 4))) = v119
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 368, 4))) = v183
	v189 = F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table(m, v181+int32(344), v181+int32(352))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L41
	} else {
		goto L52
	}
L52:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v189
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	v194 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 732, 1))) = uint8(v194)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 704, 4))) = int32(44)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	if v198 == int32(5) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 725, 1))) = uint8(v201)
	goto L55
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v27) < base.Ui32(int32(7)) {
		v219 = v193
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 100, 4))) = v220
	base.Simd_p_fx981(m, v112, v219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 200, 4))) = int32(0)
	v238 = m.G0
	v240 = v238 - int32(32)
	v242 = v240 + int32(16)
	v243 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8))) = v243
	v246 = v240 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 8))) = v243
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(176))), 0, 8))) = v251
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(184))), 0, 8))) = v255
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(192))), 0, 8))) = v259
	goto L62
L57:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v207 = int32(6)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 108, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
	v213 = m.T0[v212].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v206, v109, v207, int32(8573909), v207, int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L41
	} else {
		goto L58
	}
L58:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	if v213 != 0 {
		v219 = v215
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v216 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 723, 1))) = uint8(v216)
	v219 = v215
	goto L56
L60:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 172, 4))) = int32(0)
	v273 = m.G0
	v275 = v273 - int32(32)
	v277 = v275 + int32(16)
	v278 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 8))) = v278
	v281 = v275 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8))) = v278
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 8, 8))) = v278
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(148))), 0, 8))) = v286
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(156))), 0, 8))) = v290
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(164))), 0, 8))) = v294
	goto L66
L62:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 228, 4))) = int32(0)
	v308 = m.G0
	v310 = v308 - int32(32)
	v312 = v310 + int32(16)
	v313 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
	v316 = v310 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 8))) = v313
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(204))), 0, 8))) = v321
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(212))), 0, 8))) = v325
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(220))), 0, 8))) = v329
	goto L70
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 552, 4)))
	goto L72
L70:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	v353 = base.AtomicRmwAdd64(m, int32(0), int32(27500984), int64(1))
	v355 = v353 & int64(281474976710655)
	if v355 == int64(4294967295) {
		goto L72
	} else {
		goto L74
	}
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 736, 8))) = v353
	v365 = v334
	goto L47
L74:
	;
	if v355 == int64(0) {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	goto L93
L77:
	;
	goto L80
L78:
	;
	goto L79
L79:
	;
	goto L89
L80:
	;
	v385 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, l0, v365, l2|int32(8))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 700, 4)))
	if v387 == int32(0) {
		goto L76
	} else {
		goto L84
	}
L82:
	;
	goto L15
L83:
	;
	goto L81
L84:
	;
	goto L85
L85:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v365)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L79
L87:
	;
	goto L15
L88:
	;
	goto L86
L89:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v395 = F_lf_hash_delete(m, int32(27751948), v393, v394, v27)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v620 = int32(0)
	goto L2
L91:
	;
	goto L15
L92:
	;
	goto L90
L93:
	;
	v399 = v101 + int32(400)
	v400 = F___pthread_mutex_lock(m, v399)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 396, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 232, 4))) = v101
	v403 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 392, 1))) = uint8(v403)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 488, 4))) = v405 + int32(1)
	v409 = F___pthread_mutex_unlock(m, v399)
	mBase = m.M
	F__Z9tdc_purgeb(m, v403)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if l3 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L15
L96:
	;
	goto L94
L97:
	;
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3840, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3840, 8))) = v413 + int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L99
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 840, 4))) = int32(0)
	v580 = v365
	goto L11
L100:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v424 = F_lf_hash_search_using_hash_value(m, int32(27751948), v422, v28, v423, v27)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v424 == int32(0) {
		goto L25
	} else {
		goto L104
	}
L102:
	;
	goto L15
L103:
	;
	goto L101
L104:
	;
	goto L26
L105:
	;
	v447 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18770620), int32(0), 4)))))
	goto L108
L106:
	;
	goto L107
L107:
	;
	goto L127
L108:
	;
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	v450 = base.I64_rem_u_s(v448, base.I64_extend_i32_u(v447))
	v451 = base.I32_wrap_i64(v450)
	v453 = v451 << (uint(int32(6)) % 32)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
	F__ZN20Table_cache_instance25lock_and_check_contentionEjj(m, v453+v455, v447, v451)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+v451*int32(68))), 568, 4)))
	if v462 != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L15
L111:
	;
	goto L109
L112:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 12, 4)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4)))
	if v464 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L114
L114:
	;
	goto L124
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 12, 4))) = v463
	goto L117
L116:
	;
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 32, 4))) = l0
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 24, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
	v473 = v470 + v451<<(uint(int32(6))%32)
	if v468 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v474 = v468
	goto L120
L119:
	;
	v474 = v473
	goto L120
L120:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 28, 4))) = v475
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4))) = v468
	goto L121
L121:
	;
	v478 = F___pthread_mutex_unlock(m, v473)
	mBase = m.M
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v462
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v481 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v480, int32(8), 4))), uint32(v481))
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3832, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3832, 8))) = v484 + int64(1)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 396, 4)))
	v620 = v488
	goto L2
L124:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
	v492 = F___pthread_mutex_unlock(m, v490+v453)
	mBase = m.M
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3840, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3840, 8))) = v495 + int64(1)
	goto L107
L127:
	;
	v503 = v434 + int32(400)
	v504 = F___pthread_mutex_lock(m, v503)
	mBase = m.M
	goto L128
L128:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 396, 4)))
	if v505 != 0 {
		goto L12
	} else {
		goto L130
	}
L130:
	;
	goto L131
L131:
	;
	v506 = F___pthread_mutex_unlock(m, v503)
	mBase = m.M
	goto L132
L132:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v508 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v507, int32(8), 4))), uint32(v508))
	F_sched_yield(m)
	mBase = m.M
	goto L16
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 704, 4)))
	F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m, v505, v537, v538)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L7
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 727, 1))))
	if l2&int32(2) != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L10
L139:
	;
	if v44 != 0 {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	if v541&int32(1) == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m, v505, int32(7), int32(44))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L7
	} else {
		goto L142
	}
L142:
	;
	goto L10
L143:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 488, 4))) = v558 + int32(1)
	v562 = F___pthread_mutex_unlock(m, v503)
	mBase = m.M
	if v558 != 0 {
		v580 = v505
		goto L11
	} else {
		goto L147
	}
L144:
	;
	if v541&int32(1) != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m, v505, int32(6), int32(44))
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L7
	} else {
		goto L146
	}
L146:
	;
	goto L10
L147:
	;
	v564 = F___pthread_mutex_lock(m, int32(27751920))
	mBase = m.M
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 484, 4)))
	if v565 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 480, 4)))
	if v566 != 0 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	goto L150
L150:
	;
	v575 = F___pthread_mutex_unlock(m, int32(27751920))
	mBase = m.M
	v580 = v505
	goto L11
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4))) = v566
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 480, 8))) = int64(0)
	goto L150
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 484, 4))) = v565
	goto L151
L153:
	;
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770612, 0, 4))) = v565
	goto L151
L155:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v580)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L7
	} else {
		goto L156
	}
L156:
	;
	v620 = int32(1)
	goto L2
}
