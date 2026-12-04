package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Field_float4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 float32
	_ = v23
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
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v4 != int32(1) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, float32, int32) int32)(m, l1, v23, v24)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v27
		}
	} else {
		if l1 == int32(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32, float32, int32) int32)(m, l1, v23, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				return v27
			}
		} else {
			v12 = F___dynamic_cast(m, l1, int32(16009956), int32(16010112), int32(0))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v23 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4)))
					v27 = m.T0[v26].(func(*base.Module, int32, float32, int32) int32)(m, l1, v23, v24)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						return v27
					}
				} else {
					v18 = F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m, l0, v12)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						return v18
					}
				}
			}
		}
	}
}
func F__ZN11Field_float5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4))) = v3
	return v3
}
func F__ZN11Field_float7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v12
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v17 = F__ZNK5Float9to_stringEP6Stringj(m, v9+int32(12), l1, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 != 0 {
			v22 = int32(0)
			F_my_error(m, int32(1041), v22, v22)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(16)
				return l1
			}
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			if v26 != int32(1) {
				m.G0 = v9 + int32(16)
				return l1
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v31 = v29 - v30
				if v31 <= int32(0) {
					m.G0 = v9 + int32(16)
					return l1
				} else {
					v38 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v29+int32(1))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v38 != 0 {
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v42 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v29)), 0, 1))) = uint8(v42)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v46 = v44 + v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v48 = v44 + v47
							if v47 == v42 {
							} else {
								if base.Ui32(v47) < base.Ui32(int32(16)) {
									v90 = v46
									v91 = v48
									v95 = v47
									v101 = v95 & int32(3)
									if v101 != 0 {
										v104 = v90
										v105 = v91
										v107 = v101
										for {
											v112 = int32(1)
											v113 = v104 - v112
											v115 = v105 - v112
											v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v116)
											v119 = v107 - v112
											if v119 != 0 {
												v104 = v113
												v105 = v115
												v107 = v119
												continue
											} else {
												break
											}
											break
										}
										v120 = v113
										v121 = v115
										v125 = v95 & int32(-4)
									} else {
										v120 = v90
										v121 = v91
										v125 = v95
									}
									if base.Ui32(v95-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v130 = int32(4)
										v137 = v120 - v130
										v138 = v121 - v130
										v139 = v125
										for {
											v142 = int32(3)
											v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v142)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v142)), 0, 1))) = uint8(v146)
											v148 = int32(2)
											v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v148)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v148)), 0, 1))) = uint8(v152)
											v154 = int32(1)
											v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v154)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v154)), 0, 1))) = uint8(v158)
											v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v160)
											v162 = int32(4)
											v167 = v139 - v162
											if v167 != 0 {
												v137 = v137 - v162
												v138 = v138 - v162
												v139 = v167
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v46-v48) {
										v90 = v46
										v91 = v48
										v95 = v47
										v101 = v95 & int32(3)
										if v101 != 0 {
											v104 = v90
											v105 = v91
											v107 = v101
											for {
												v112 = int32(1)
												v113 = v104 - v112
												v115 = v105 - v112
												v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v116)
												v119 = v107 - v112
												if v119 != 0 {
													v104 = v113
													v105 = v115
													v107 = v119
													continue
												} else {
													break
												}
												break
											}
											v120 = v113
											v121 = v115
											v125 = v95 & int32(-4)
										} else {
											v120 = v90
											v121 = v91
											v125 = v95
										}
										if base.Ui32(v95-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v130 = int32(4)
											v137 = v120 - v130
											v138 = v121 - v130
											v139 = v125
											for {
												v142 = int32(3)
												v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v142)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v142)), 0, 1))) = uint8(v146)
												v148 = int32(2)
												v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v148)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v148)), 0, 1))) = uint8(v152)
												v154 = int32(1)
												v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v154)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v154)), 0, 1))) = uint8(v158)
												v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v160)
												v162 = int32(4)
												v167 = v139 - v162
												if v167 != 0 {
													v137 = v137 - v162
													v138 = v138 - v162
													v139 = v167
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v61 = int32(16)
										v68 = v47 & int32(-16)
										v74 = v48 - v61
										v75 = v46 - v61
										v78 = v68
										for {
											v79 = int32(0)
											base.Simd_p_fx0(m, v74, v75)
											v83 = int32(16)
											v88 = v78 - v83
											if v88 != 0 {
												v74 = v74 - v83
												v75 = v75 - v83
												v78 = v88
												continue
											} else {
												break
											}
											break
										}
										if v47 == v68 {
										} else {
											v90 = v46 - v68
											v91 = v48 - v68
											v95 = v47 & int32(15)
											v101 = v95 & int32(3)
											if v101 != 0 {
												v104 = v90
												v105 = v91
												v107 = v101
												for {
													v112 = int32(1)
													v113 = v104 - v112
													v115 = v105 - v112
													v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v116)
													v119 = v107 - v112
													if v119 != 0 {
														v104 = v113
														v105 = v115
														v107 = v119
														continue
													} else {
														break
													}
													break
												}
												v120 = v113
												v121 = v115
												v125 = v95 & int32(-4)
											} else {
												v120 = v90
												v121 = v91
												v125 = v95
											}
											if base.Ui32(v95-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v130 = int32(4)
												v137 = v120 - v130
												v138 = v121 - v130
												v139 = v125
												for {
													v142 = int32(3)
													v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v142)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v142)), 0, 1))) = uint8(v146)
													v148 = int32(2)
													v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v148)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v148)), 0, 1))) = uint8(v152)
													v154 = int32(1)
													v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v154)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v154)), 0, 1))) = uint8(v158)
													v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v160)
													v162 = int32(4)
													v167 = v139 - v162
													if v167 != 0 {
														v137 = v137 - v162
														v138 = v138 - v162
														v139 = v167
														continue
													} else {
														break
													}
													break
												}
											}
										}
									}
								}
							}
							if v31 != 0 {
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								base.MemoryFill(m, v176, int32(48), v31)
							} else {
							}
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179
						}
						m.G0 = v9 + int32(16)
						return l1
					}
				}
			}
		}
	}
}
func F__ZN11Field_short4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v5 != int32(1) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v24 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v27 != 0 {
			v28 = v24 & int64(65535)
		} else {
			v28 = v24
		}
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int64) int32)(m, l1, v28)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return v31
		}
	} else {
		if l1 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v24 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v27 != 0 {
				v28 = v24 & int64(65535)
			} else {
				v28 = v24
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int64) int32)(m, l1, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				return v31
			}
		} else {
			v13 = F___dynamic_cast(m, l1, int32(16009956), int32(16010112), int32(0))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v24 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
					if v27 != 0 {
						v28 = v24 & int64(65535)
					} else {
						v28 = v24
					}
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32, int64) int32)(m, l1, v28)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						return v31
					}
				} else {
					v19 = F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m, l0, v13)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						return v19
					}
				}
			}
		}
	}
}
func F__ZN11Field_short7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v7 != 0 {
		v8 = v4 & int64(65535)
	} else {
		v8 = v4
	}
	return v8
}
func F__ZN11Field_short8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v9 != 0 {
		v10 = base.F64_convert_i32_u(v4 & int32(65535))
	} else {
		v10 = base.F64_convert_i32_s(v4)
	}
	return v10
}
func F__ZN11Field_timef10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v5 = int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = F__ZN13Binary_string4copyEPKcm(m, l1, v11, int32(base.Ui32(v4+v5)>>(uint(v5)%32))+int32(3))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return v12
	}
}
func F__ZN11Field_timef5resetEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v20 int64
	_ = v20
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v98 int32
	_ = v98
	v2 = int64(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	if base.Ui32(v4) <= base.Ui32(int32(6)) {
		v9 = int32(1) << (uint(v4) % 32)
		if v9&int32(6) != 0 {
			v32 = int64(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 1))) = uint8(v32)
			v38 = base.I64_rem_s(v2, int64(16777216))
			v41 = base.I32_div_s(base.I32_wrap_i64(v38), int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 3, 1))) = uint8(v41)
			v47 = base.I32_wrap_i64(v32) ^ int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v47)
		} else {
			if v9&int32(24) != 0 {
				v50 = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 1))) = uint8(v50)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 1))) = uint8(v50)
				v56 = base.I64_rem_s(v2, int64(16777216))
				v59 = base.I32_div_s(base.I32_wrap_i64(v56), int32(100))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v59)
				v65 = base.I32_wrap_i64(v50) ^ int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v65)
				v68 = int32(base.Ui32(v59) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 3, 1))) = uint8(v68)
			} else {
				if int32(1)<<(uint(v4)%32)&int32(96) != 0 {
					v70 = base.I32_wrap_i64(v2)
					v71 = int32(8)
					v77 = v70<<(uint(v71)%32) | int32(base.Ui32(v70&int32(65280))>>(uint(v71)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 2))) = uint16(v77)
					v81 = base.I32_wrap_i64(int64(0))
					v98 = int32(0)
					__sv5, __sv5__h = base.Simd_p_i8x16_splat(v81)
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), v81)
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v70)>>(uint(int32(24))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v70)>>(uint(int32(16))%32)))
					__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
					base.Simd_p_v128_store32_lane(m, v3, v98, v98, __sv1, __sv1__h)
				} else {
					v20 = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 1))) = uint8(v20)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 1))) = uint8(v20)
					v29 = base.I32_wrap_i64(v20) ^ int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v29)
				}
			}
		}
	} else {
		v20 = int64(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 1))) = uint8(v20)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 1))) = uint8(v20)
		v29 = base.I32_wrap_i64(v20) ^ int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v29)
	}
	return int32(0)
}
