package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN28Item_func_latlongfromgeohash8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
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
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 float64
	_ = v142
	var v143 float64
	_ = v143
	var v147 float64
	_ = v147
	v6 = float64(0)
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
	if v16 != 0 {
		v147 = v6
		m.G0 = v10 + int32(80)
		return v147
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return float64(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v19)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return float64(0)
			} else {
				v28 = v25 - int32(251)
				if int32(1)<<(uint(v28)%32)&int32(25) != 0 {
					v36 = base.B2i32(base.Ui32(v28) <= base.Ui32(int32(4)))
				} else {
					v36 = int32(0)
				}
				if v36 != 0 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 148, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, v49, l0+int32(128))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return float64(0)
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))))
						if v58 == int32(1) {
							v61 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))) = uint8(v61)
							v147 = v6
							m.G0 = v10 + int32(80)
							return v147
						} else {
							v64 = v54 + int32(4)
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
							if v65 == int32(0) {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
								if v68 != 0 {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
									if v69 != 0 {
										v74 = v68
										v75 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
										m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return float64(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
											F_my_error(m, int32(1411), int32(0), v10+int32(16))
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return float64(0)
											} else {
												v147 = v6
												m.G0 = v10 + int32(80)
												return v147
											}
										}
									} else {
										v71 = F__ZN13Binary_string11realloc_rawEm(m, v64, int32(1))
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return float64(0)
										} else {
											if v71 != 0 {
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v74 = v73
												v75 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
											}
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
											m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return float64(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
												F_my_error(m, int32(1411), int32(0), v10+int32(16))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return float64(0)
												} else {
													v147 = v6
													m.G0 = v10 + int32(80)
													return v147
												}
											}
										}
									}
								} else {
									v71 = F__ZN13Binary_string11realloc_rawEm(m, v64, int32(1))
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return float64(0)
									} else {
										if v71 != 0 {
										} else {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v74 = v73
											v75 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
										}
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
										m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return float64(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
											F_my_error(m, int32(1411), int32(0), v10+int32(16))
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return float64(0)
											} else {
												v147 = v6
												m.G0 = v10 + int32(80)
												return v147
											}
										}
									}
								}
							} else {
								v96 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = v96
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v96
								v104 = F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_(m, v54, v10-int32(-64), v10+int32(56))
								mBase = m.M
								if v104 != 0 {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
									if v106 != 0 {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
										if base.Ui32(v105) < base.Ui32(v107) {
											v114 = v106
											v116 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
											m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return float64(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
												F_my_error(m, int32(1411), int32(0), v10+int32(32))
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return float64(0)
												} else {
													v147 = v6
													m.G0 = v10 + int32(80)
													return v147
												}
											}
										} else {
											v111 = F__ZN13Binary_string11realloc_rawEm(m, v64, v105+int32(1))
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return float64(0)
											} else {
												if v111 != 0 {
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
													v114 = v113
													v116 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
												}
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
												m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
												mBase = m.M
												v125 = m.ExcPending
												if v125 != 0 {
													return float64(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
													F_my_error(m, int32(1411), int32(0), v10+int32(32))
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return float64(0)
													} else {
														v147 = v6
														m.G0 = v10 + int32(80)
														return v147
													}
												}
											}
										}
									} else {
										v111 = F__ZN13Binary_string11realloc_rawEm(m, v64, v105+int32(1))
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return float64(0)
										} else {
											if v111 != 0 {
											} else {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v114 = v113
												v116 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
											}
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
											m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return float64(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
												F_my_error(m, int32(1411), int32(0), v10+int32(32))
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return float64(0)
												} else {
													v147 = v6
													m.G0 = v10 + int32(80)
													return v147
												}
											}
										}
									}
								} else {
									v137 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v137)
									v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
									if v139 == int32(1) {
										v142 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8)))
										v147 = v142
									} else {
										v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8)))
										v147 = v143
									}
									m.G0 = v10 + int32(80)
									return v147
								}
							}
						}
					}
				} else {
					switch v25 - int32(6) {
					case 0, 9:
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 148, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, v49, l0+int32(128))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return float64(0)
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))))
							if v58 == int32(1) {
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))) = uint8(v61)
								v147 = v6
								m.G0 = v10 + int32(80)
								return v147
							} else {
								v64 = v54 + int32(4)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
								if v65 == int32(0) {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
									if v68 != 0 {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
										if v69 != 0 {
											v74 = v68
											v75 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
											m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return float64(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
												F_my_error(m, int32(1411), int32(0), v10+int32(16))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return float64(0)
												} else {
													v147 = v6
													m.G0 = v10 + int32(80)
													return v147
												}
											}
										} else {
											v71 = F__ZN13Binary_string11realloc_rawEm(m, v64, int32(1))
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												return float64(0)
											} else {
												if v71 != 0 {
												} else {
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
													v74 = v73
													v75 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
												}
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
												m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return float64(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
													F_my_error(m, int32(1411), int32(0), v10+int32(16))
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return float64(0)
													} else {
														v147 = v6
														m.G0 = v10 + int32(80)
														return v147
													}
												}
											}
										}
									} else {
										v71 = F__ZN13Binary_string11realloc_rawEm(m, v64, int32(1))
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return float64(0)
										} else {
											if v71 != 0 {
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v74 = v73
												v75 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v75)
											}
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 860, 4)))
											m.T0[v82].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return float64(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8592095)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v78
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v88
												F_my_error(m, int32(1411), int32(0), v10+int32(16))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return float64(0)
												} else {
													v147 = v6
													m.G0 = v10 + int32(80)
													return v147
												}
											}
										}
									}
								} else {
									v96 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = v96
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v96
									v104 = F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_(m, v54, v10-int32(-64), v10+int32(56))
									mBase = m.M
									if v104 != 0 {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
										if v106 != 0 {
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
											if base.Ui32(v105) < base.Ui32(v107) {
												v114 = v106
												v116 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
												m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
												mBase = m.M
												v125 = m.ExcPending
												if v125 != 0 {
													return float64(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
													F_my_error(m, int32(1411), int32(0), v10+int32(32))
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return float64(0)
													} else {
														v147 = v6
														m.G0 = v10 + int32(80)
														return v147
													}
												}
											} else {
												v111 = F__ZN13Binary_string11realloc_rawEm(m, v64, v105+int32(1))
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													return float64(0)
												} else {
													if v111 != 0 {
													} else {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
														v114 = v113
														v116 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
													}
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
													m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
													mBase = m.M
													v125 = m.ExcPending
													if v125 != 0 {
														return float64(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
														F_my_error(m, int32(1411), int32(0), v10+int32(32))
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															return float64(0)
														} else {
															v147 = v6
															m.G0 = v10 + int32(80)
															return v147
														}
													}
												}
											}
										} else {
											v111 = F__ZN13Binary_string11realloc_rawEm(m, v64, v105+int32(1))
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return float64(0)
											} else {
												if v111 != 0 {
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
													v114 = v113
													v116 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v114)), 0, 1))) = uint8(v116)
												}
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 860, 4)))
												m.T0[v123].(func(*base.Module, int32, int32))(m, v10+int32(72), l0)
												mBase = m.M
												v125 = m.ExcPending
												if v125 != 0 {
													return float64(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8592095)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v119
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129
													F_my_error(m, int32(1411), int32(0), v10+int32(32))
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return float64(0)
													} else {
														v147 = v6
														m.G0 = v10 + int32(80)
														return v147
													}
												}
											}
										}
									} else {
										v137 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v137)
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
										if v139 == int32(1) {
											v142 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8)))
											v147 = v142
										} else {
											v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8)))
											v147 = v143
										}
										m.G0 = v10 + int32(80)
										return v147
									}
								}
							}
						}
					default:
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
						if v41 != 0 {
							v42 = int32(8502496)
						} else {
							v42 = int32(8592103)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v42
						F_my_error(m, int32(3037), int32(0), v10)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return float64(0)
						} else {
							v147 = v6
							m.G0 = v10 + int32(80)
							return v147
						}
					}
				}
			}
		}
	}
}
