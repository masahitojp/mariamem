package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common16create_item_copyEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v42 int64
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
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(112))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16322112)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(18769848)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
			v25 = int32(1)
			v26 = v24 & v25
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))) = uint8(v26)
			v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v34 = v28&v25 | v31&int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v34)
			v36 = int32(4)
			base.Simd_p_fx113(m, l2, v18)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v40
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 8))) = v42
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v48 = int32(m.ExcTag)
				v49 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				v52 = F__ZN16Item_basic_valueD2Ev(m, v18)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
				} else {
					{
						m.ExcTag = uint32(v48)
						m.ExcVals[0] = uint64(v49)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v55 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 1))) = uint8(v55)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16955696)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v46
				return v8
			}
		} else {
			return v8
		}
	}
}
func F__ZNK29Type_handler_timestamp_common25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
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
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = int32(6)
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v16) <= base.Ui32(v17) {
		v20 = v16
	} else {
		v20 = v17
	}
	v21 = int32(1)
	v26 = int32(base.Ui32(v20+v21)>>(uint(v21)%32)) + int32(4)
	v30 = F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m, v10+int32(20), v15, l2, int32(0))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 26, 1))))
		if v34 == int32(0) {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			if v37 != 0 {
				v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
				if v49&int32(1) != 0 {
					v52 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v52)
					v56 = l1 + v52
				} else {
					v56 = l1
				}
				if v26 != v37 {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
					v61 = v59 - int32(5)
					if base.Ui32(v61) < base.Ui32(int32(3)) {
						v69 = v61<<(uint(int32(1))%32) + int32(2)
					} else {
						v69 = int32(0)
					}
					F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v10, v58, v69)
					mBase = m.M
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
					v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						v95 = int32(m.ExcTag)
						v96 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
						if v99 == int32(1) {
							v102 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v102)
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							F_my_free(m, v104)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								m.ExcPending = 0
								m.G0 = v10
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
									m.ExcTag = uint32(v95)
									m.ExcVals[0] = uint64(v96)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v95)
								m.ExcVals[0] = uint64(v96)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v73 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
							v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								v95 = int32(m.ExcTag)
								v96 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v99 == int32(1) {
									v102 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v102)
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v104)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										m.ExcPending = 0
										m.G0 = v10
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
											m.ExcTag = uint32(v95)
											m.ExcVals[0] = uint64(v96)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v95)
										m.ExcVals[0] = uint64(v96)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
								v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v15, l2)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									v95 = int32(m.ExcTag)
									v96 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
									if v99 == int32(1) {
										v102 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v102)
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										F_my_free(m, v104)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											m.ExcPending = 0
											m.G0 = v10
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
												m.ExcTag = uint32(v95)
												m.ExcVals[0] = uint64(v96)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v95)
											m.ExcVals[0] = uint64(v96)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v90 = v81
									v91 = F__ZNK9Timestamp9to_nativeEP6Nativej(m, v10, v30, v90)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										v95 = int32(m.ExcTag)
										v96 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
										if v99 == int32(1) {
											v102 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v102)
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											F_my_free(m, v104)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												m.ExcPending = 0
												m.G0 = v10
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
													m.ExcTag = uint32(v95)
													m.ExcVals[0] = uint64(v96)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v95)
												m.ExcVals[0] = uint64(v96)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v26 == int32(0) {
											v122 = v26
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											base.MemoryCopy(m, v56, v118, v26)
											v122 = v26
										}
										v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
										if v124 == int32(1) {
											v127 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											F_my_free(m, v129)
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(48)
												return v122
											}
										} else {
											m.G0 = v10 + int32(48)
											return v122
										}
									}
								}
							}
						} else {
							v83 = int32(6)
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
							if base.Ui32(v83) <= base.Ui32(v84) {
								v87 = v83
							} else {
								v87 = v84
							}
							v90 = v87
							v91 = F__ZNK9Timestamp9to_nativeEP6Nativej(m, v10, v30, v90)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								v95 = int32(m.ExcTag)
								v96 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v99 == int32(1) {
									v102 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v102)
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v104)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										m.ExcPending = 0
										m.G0 = v10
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
											m.ExcTag = uint32(v95)
											m.ExcVals[0] = uint64(v96)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v95)
										m.ExcVals[0] = uint64(v96)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v26 == int32(0) {
									v122 = v26
								} else {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									base.MemoryCopy(m, v56, v118, v26)
									v122 = v26
								}
								v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v124 == int32(1) {
									v127 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v129)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(48)
										return v122
									}
								} else {
									m.G0 = v10 + int32(48)
									return v122
								}
							}
						}
					}
				} else {
					if v26 == int32(0) {
						v122 = v26
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						base.MemoryCopy(m, v56, v118, v26)
						v122 = v26
					}
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
					if v124 == int32(1) {
						v127 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						F_my_free(m, v129)
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(48)
							return v122
						}
					} else {
						m.G0 = v10 + int32(48)
						return v122
					}
				}
			} else {
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
				if v39&int32(1) != 0 {
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v42)
					v122 = v42
				} else {
					if v26 == int32(0) {
						v122 = v26
					} else {
						base.MemoryFill(m, l1, int32(0), v26)
						v122 = v26
					}
				}
				v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
				if v124 == int32(1) {
					v127 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					F_my_free(m, v129)
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(48)
						return v122
					}
				} else {
					m.G0 = v10 + int32(48)
					return v122
				}
			}
		} else {
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			if v39&int32(1) != 0 {
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v42)
				v122 = v42
			} else {
				if v26 == int32(0) {
					v122 = v26
				} else {
					base.MemoryFill(m, l1, int32(0), v26)
					v122 = v26
				}
			}
			v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
			if v124 == int32(1) {
				v127 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v127)
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				F_my_free(m, v129)
				mBase = m.M
				v131 = m.ExcPending
				if v131 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v137 = m.ExcPending
					if v137 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(48)
					return v122
				}
			} else {
				m.G0 = v10 + int32(48)
				return v122
			}
		}
	}
}
