package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14-int32(8))), 0, 4)))
	v18 = l0 + v17
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14-int32(4))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v22 == v23 {
		v25 = int32(0)
		if v25 <= l3 {
			v28 = int32(0)
			if v17 == v28-l3 {
				v32 = v18
			} else {
				v32 = v28
			}
			v172 = v32
			m.G0 = v12 - int32(-64)
			return v172
		} else {
			if l3 == int32(-2) {
				v172 = v25
				m.G0 = v12 - int32(-64)
				return v172
			} else {
				v36 = v10 + int32(-36)
				v37 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = v37
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-28))), 0, 8))) = v37
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-20))), 0, 8))) = v37
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v37
				v49 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 8))) = int64(72057594037927937)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l2
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
				m.T0[v62].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, v10+int32(-60), v18, v18, int32(1), v49)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					if v68 == int32(1) {
						v71 = v18
					} else {
						v71 = int32(0)
					}
					v172 = v71
					m.G0 = v12 - int32(-64)
					return v172
				}
			}
		}
	} else {
		if l3 < int32(0) {
			v111 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-13))), 0, 8))) = v111
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-20))), 0, 8))) = v111
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-28))), 0, 8))) = v111
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-36))), 0, 8))) = v111
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v111
			v127 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v127
			v129 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 59, 1))) = uint8(v129)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l2
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 4)))
			m.T0[v140].(func(*base.Module, int32, int32, int32, int32, int32))(m, v21, v10+int32(-60), v18, v129, v127)
			mBase = m.M
			v142 = m.ExcPending
			if v142 != 0 {
				return int32(0)
			} else {
				v143 = int32(0)
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
				switch v144 {
				case 0:
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
					if v147 == int32(1) {
						v150 = v145
					} else {
						v150 = int32(0)
					}
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
					if v152 == int32(1) {
						v155 = v150
					} else {
						v155 = int32(0)
					}
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
					if v157 == int32(1) {
						v160 = v155
					} else {
						v160 = int32(0)
					}
					v172 = v160
				case 1:
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					if v161 != int32(1) {
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
						if v164 != 0 {
							v172 = v143
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
							if v165 != int32(1) {
								v172 = v143
							} else {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
								if v168 != int32(1) {
									v172 = v143
								} else {
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v172 = v171
								}
							}
						}
					} else {
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v172 = v171
					}
				default:
					v172 = v143
				}
				m.G0 = v12 - int32(-64)
				return v172
			}
		} else {
			v74 = l0 - l3
			if v74 < v18 {
				v111 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-13))), 0, 8))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-20))), 0, 8))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-28))), 0, 8))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-36))), 0, 8))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v111
				v127 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v127
				v129 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 59, 1))) = uint8(v129)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l2
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 4)))
				m.T0[v140].(func(*base.Module, int32, int32, int32, int32, int32))(m, v21, v10+int32(-60), v18, v129, v127)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return int32(0)
				} else {
					v143 = int32(0)
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
					switch v144 {
					case 0:
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
						if v147 == int32(1) {
							v150 = v145
						} else {
							v150 = int32(0)
						}
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
						if v152 == int32(1) {
							v155 = v150
						} else {
							v155 = int32(0)
						}
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
						if v157 == int32(1) {
							v160 = v155
						} else {
							v160 = int32(0)
						}
						v172 = v160
					case 1:
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
						if v161 != int32(1) {
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
							if v164 != 0 {
								v172 = v143
							} else {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
								if v165 != int32(1) {
									v172 = v143
								} else {
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
									if v168 != int32(1) {
										v172 = v143
									} else {
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
										v172 = v171
									}
								}
							}
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v172 = v171
						}
					default:
						v172 = v143
					}
					m.G0 = v12 - int32(-64)
					return v172
				}
			} else {
				v78 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-20))), 0, 8))) = v78
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-28))), 0, 8))) = v78
				v85 = v10 + int32(-36)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = v78
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v78
				v90 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v90
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 8))) = int64(72057594037927937)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v74
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v21
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
				m.T0[v103].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v21, v10+int32(-60), v18, v18, int32(1), v90)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					return int32(0)
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
					if v106 != 0 {
						v172 = v74
						m.G0 = v12 - int32(-64)
						return v172
					} else {
						v111 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-13))), 0, 8))) = v111
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-20))), 0, 8))) = v111
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-28))), 0, 8))) = v111
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(-36))), 0, 8))) = v111
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v111
						v127 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v127
						v129 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 59, 1))) = uint8(v129)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l2
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 4)))
						m.T0[v140].(func(*base.Module, int32, int32, int32, int32, int32))(m, v21, v10+int32(-60), v18, v129, v127)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							v143 = int32(0)
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
							switch v144 {
							case 0:
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
								if v147 == int32(1) {
									v150 = v145
								} else {
									v150 = int32(0)
								}
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
								if v152 == int32(1) {
									v155 = v150
								} else {
									v155 = int32(0)
								}
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
								if v157 == int32(1) {
									v160 = v155
								} else {
									v160 = int32(0)
								}
								v172 = v160
							case 1:
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
								if v161 != int32(1) {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
									if v164 != 0 {
										v172 = v143
									} else {
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
										if v165 != int32(1) {
											v172 = v143
										} else {
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
											if v168 != int32(1) {
												v172 = v143
											} else {
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
												v172 = v171
											}
										}
									}
								} else {
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v172 = v171
								}
							default:
								v172 = v143
							}
							m.G0 = v12 - int32(-64)
							return v172
						}
					}
				}
			}
		}
	}
}
func F_delete_dynamic_element(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = v5 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v11 = (v7 - l1) * v10
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = v12 + l1*v10
		base.MemoryCopy(m, v14, v14+v10, v11)
	} else {
	}
	return
}
func F_dynamic_column_decimal_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int64
	_ = v56
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v130 int64
	_ = v130
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	v4 = int32(0)
	v5 = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l0 + int32(8)
	if l2 == v4 {
		v195 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v195
L2:
	;
	v32 = l1 + l2
	v34 = int32(1)
	v38 = v5
	v39 = v5
	v40 = v5
	goto L4
L3:
	;
	v76 = l1 + v74
	if l2 == v74 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v48 = v34 + l1
	v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48-int32(1))), 0, 1))))
	v56 = base.I64_extend_i32_u(v51&int32(127))<<(uint(v39)%64) + v40
	if int32(0) <= v51 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v74 = v34
	v75 = v56
	goto L3
L6:
	;
	goto L5
L7:
	;
	if base.Ui32(v32) <= base.Ui32(v48) {
		v74 = v4
		v75 = v5
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if base.B2i32(base.Ui64(int64(8)) < base.Ui64(v38)) == int32(0) {
		v34 = v34 + int32(1)
		v38 = v38 + int64(1)
		v39 = v39 + int64(7)
		v40 = v56
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v74 = v4
	v75 = v5
	goto L3
L10:
	;
	v134 = int32(-1)
	if v74 == int32(0) {
		v195 = v134
		goto L1
	} else {
		goto L20
	}
L11:
	;
	v121 = int32(0)
	v130 = v5
	goto L10
L12:
	;
	goto L13
L13:
	;
	v79 = int64(0)
	v83 = int32(1)
	v87 = v79
	v88 = v79
	v89 = v79
	goto L14
L14:
	;
	v97 = v83 + v76
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(1))), 0, 1))))
	v105 = base.I64_extend_i32_u(v100&int32(127))<<(uint(v88)%64) + v89
	if int32(0) <= v100 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v121 = v83
	v130 = v105
	goto L10
L16:
	;
	goto L15
L17:
	;
	v108 = int32(0)
	if base.Ui32(v32) <= base.Ui32(v97) {
		v121 = v108
		v130 = v5
		goto L10
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui64(int64(8)) < base.Ui64(v87)) == int32(0) {
		v83 = v83 + int32(1)
		v87 = v87 + int64(1)
		v88 = v88 + int64(7)
		v89 = v105
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v121 = v108
	v130 = v5
	goto L10
L20:
	;
	if v121 == int32(0) {
		v195 = v134
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if base.Ui64(int64(81)) < base.Ui64(v75) {
		v195 = v134
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if base.Ui64(int64(81)) < base.Ui64(v130) {
		v195 = v134
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v143 = base.I32_wrap_i64(v130)
	v145 = v143 + base.I32_wrap_i64(v75)
	if base.Ui32(v145-int32(82)) < base.Ui32(int32(-81)) {
		v195 = v134
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v151 = l2 - (v121 + v74)
	if base.Ui32(int32(36)) < base.Ui32(v151) {
		v195 = v134
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v155 = v145 - v143
	v156 = int32(9)
	v157 = base.I32_div_s(v155, v156)
	v158 = int32(-36)
	v160 = int32(2)
	v163 = int32(16037232)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157*v158+v155<<(uint(v160)%32)+v163)), 0, 4)))
	v167 = base.I32_div_u_s(v143, v156)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167*v158+v143<<(uint(v160)%32)+v163)), 0, 4)))
	goto L26
L26:
	;
	if v165+(v157+v167)<<(uint(v160)%32)+v179 != v151 {
		v195 = v134
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v187 = F_bin2decimal(m, v121+v76, l0+int32(44), v145, v143&int32(65535))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v187 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v191 = int32(-1)
	goto L32
L31:
	;
	v191 = int32(0)
	goto L32
L32:
	;
	v195 = v191
	goto L1
}
func F_dynamic_column_get_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v121 int64
	_ = v121
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v155 int32
	_ = v155
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v506 int32
	_ = v506
	v4 = int64(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
	switch v10 {
	case 0:
		v506 = v10
		goto L1
	case 1:
		goto L13
	case 2:
		goto L12
	case 3:
		goto L11
	case 4:
		goto L10
	case 5:
		goto L9
	case 6:
		goto L8
	case 7:
		goto L7
	case 8:
		goto L5
	case 9:
		goto L4
	default:
		goto L3
	}
L1:
	;
	return v506
L2:
	;
	v506 = int32(-1)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L2
L4:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v492
	return int32(0)
L5:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(0)
	switch v383 - int32(3) {
	case 0:
		goto L69
	default:
		goto L67
	case 3:
		goto L70
	}
L6:
	;
	v379 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v379
	return v379
L7:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v339 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v339
	v342, v342__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(20), v342, v342__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))) = uint8(v339)
	if v338 != int32(3) {
		goto L6
	} else {
		goto L62
	}
L8:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	switch v199 - int32(6) {
	case 0, 3:
		goto L48
	default:
		goto L6
	}
L9:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v196 = F_dynamic_column_decimal_read(m, l1, v194, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L42
	} else {
		goto L47
	}
L10:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v139 == int32(0) {
		goto L2
	} else {
		goto L35
	}
L11:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v131 != int32(8) {
		goto L2
	} else {
		goto L34
	}
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(8)) < base.Ui32(v75) {
		goto L2
	} else {
		goto L24
	}
L13:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(int32(8)) < base.Ui32(v12) {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v15 = int64(0)
	if v12 == int32(0) {
		v65 = v15
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v66 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v15 - v65&v66 ^ int64(base.Ui64(v65)>>(uint(v66)%64))
	return int32(0)
L16:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v12 == int32(1) {
		v65 = v20
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v23 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v26 = v23<<(uint(int64(8))%64) | v20
	if v12 == int32(2) {
		v65 = v26
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v32 = v29<<(uint(int64(16))%64) | v26
	if v12 == int32(3) {
		v65 = v32
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v38 = v35<<(uint(int64(24))%64) | v32
	if v12 == int32(4) {
		v65 = v38
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v41 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))))
	v44 = v41<<(uint(int64(32))%64) | v38
	if v12 == int32(5) {
		v65 = v44
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v47 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 5, 1))))
	v50 = v47<<(uint(int64(40))%64) | v44
	if v12 == int32(6) {
		v65 = v50
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v53 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))))
	v56 = v53<<(uint(int64(48))%64) | v50
	if v12 == int32(7) {
		v65 = v56
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v59 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7, 1))))
	v65 = v59<<(uint(int64(56))%64) | v56
	goto L15
L24:
	;
	if v75 == int32(0) {
		v127 = int64(0)
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v127
	return int32(0)
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v82 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v75 == int32(1) {
		v127 = v82
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v85 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1, 1))))
	v88 = v85<<(uint(int64(8))%64) | v82
	if v75 == int32(2) {
		v127 = v88
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v91 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2, 1))))
	v94 = v91<<(uint(int64(16))%64) | v88
	if v75 == int32(3) {
		v127 = v94
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v97 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3, 1))))
	v100 = v97<<(uint(int64(24))%64) | v94
	if v75 == int32(4) {
		v127 = v100
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v103 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 1))))
	v106 = v103<<(uint(int64(32))%64) | v100
	if v75 == int32(5) {
		v127 = v106
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v109 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 5, 1))))
	v112 = v109<<(uint(int64(40))%64) | v106
	if v75 == int32(6) {
		v127 = v112
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v115 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 6, 1))))
	v118 = v115<<(uint(int64(48))%64) | v112
	if v75 == int32(7) {
		v127 = v118
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v121 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 7, 1))))
	v127 = v121<<(uint(int64(56))%64) | v118
	goto L25
L34:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v135
	return int32(0)
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v146 = v142
	v149 = v4
	v150 = v139 - int32(1)
	v151 = v4
	v152 = v4
	goto L36
L36:
	;
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	v160 = base.I64_extend_i32_u(v155&int32(127))<<(uint(v149)%64) + v152
	if int32(0) <= v155 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v179 = F_get_charset(m, base.I32_wrap_i64(v160), int32(16))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	goto L37
L39:
	;
	v163 = int32(-1)
	v165 = v146 + int32(1)
	if base.Ui32(v142+v139) <= base.Ui32(v165) {
		v506 = v163
		goto L1
	} else {
		goto L40
	}
L40:
	;
	if base.B2i32(base.Ui64(int64(8)) < base.Ui64(v151)) == int32(0) {
		v146 = v165
		v149 = v149 + int64(7)
		v150 = v150 - int32(1)
		v151 = v151 + int64(1)
		v152 = v160
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v506 = v163
	goto L1
L42:
	;
	return int32(0)
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v179
	if v179 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(-5)
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v146 + int32(1)
	return int32(0)
L47:
	;
	return v196
L48:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v203 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v203
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v205 & int32(31)
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 1, 1))))
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	v217 = v209<<(uint(int32(3))%32)&int32(8) | int32(base.Ui32(v214)>>(uint(int32(5))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v217
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 2, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 1, 1))))
	v225 = v219<<(uint(int32(7))%32) | int32(base.Ui32(v222)>>(uint(v203)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v225
	if base.Ui32(int32(12)) < base.Ui32(v217) {
		goto L6
	} else {
		goto L49
	}
L49:
	;
	if base.Ui32(int32(9999)) < base.Ui32(v225) {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	v231 = int32(3)
	v232 = v202 + v231
	switch v199 - v231 - v231 {
	case 0:
		goto L55
	default:
		goto L53
	case 3:
		goto L56
	}
L51:
	;
	if v334 != 0 {
		goto L6
	} else {
		goto L61
	}
L52:
	;
	goto L51
L53:
	;
	v327 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v327
	v334 = v327
	goto L52
L54:
	;
	if base.Ui32(int32(59)) < base.Ui32(v309) {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	v278 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v278
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	v281 = int32(63)
	v282 = v280 & v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v282
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1, 1))))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	v292 = v284<<(uint(int32(2))%32)&int32(60) | int32(base.Ui32(v289)>>(uint(int32(6))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v292
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 1))))
	v297 = int32(4)
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1, 1))))
	v302 = v294&v281<<(uint(v297)%32) | int32(base.Ui32(v299)>>(uint(v297)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v302
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 1))))
	v306 = int32(base.Ui32(v304) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))) = uint8(v306)
	v309 = v282
	v311 = v292
	v312 = v302
	v313 = v278
	goto L54
L56:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 1))))
	v246 = v240 | v241&int32(15)<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v246
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 3, 1))))
	v249 = int32(4)
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2, 1))))
	v256 = v248<<(uint(v249)%32)&int32(48) | int32(base.Ui32(v253)>>(uint(v249)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v256
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 3, 1))))
	v259 = int32(2)
	v260 = int32(base.Ui32(v258) >> (uint(v259) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v260
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5, 1))))
	v268 = v262 | v263&int32(3)<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v268
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5, 1))))
	v274 = int32(base.Ui32(v270)>>(uint(v259)%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))) = uint8(v274)
	v309 = v256
	v311 = v260
	v312 = v268
	v313 = base.B2i32(base.Ui32(int32(999999)) < base.Ui32(v246))
	goto L54
L57:
	;
	if base.Ui32(int32(59)) < base.Ui32(v311) {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32(int32(838)) < base.Ui32(v312) {
		goto L53
	} else {
		goto L59
	}
L59:
	;
	v320 = int32(0)
	if v313 == v320 {
		v334 = v320
		goto L52
	} else {
		goto L60
	}
L60:
	;
	goto L53
L61:
	;
	return int32(0)
L62:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v349 & int32(31)
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v361 = v353<<(uint(int32(3))%32)&int32(8) | int32(base.Ui32(v358)>>(uint(int32(5))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v361
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 2, 1))))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	v369 = v363<<(uint(int32(7))%32) | int32(base.Ui32(v366)>>(uint(int32(1))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v369
	if base.Ui32(int32(12)) < base.Ui32(v361) {
		goto L6
	} else {
		goto L63
	}
L63:
	;
	if base.Ui32(v369) < base.Ui32(int32(10000)) {
		v506 = v339
		goto L1
	} else {
		goto L64
	}
L64:
	;
	goto L6
L65:
	;
	return v490
L66:
	;
	goto L65
L67:
	;
	v483 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v483
	v490 = v483
	goto L66
L68:
	;
	if base.Ui32(int32(59)) < base.Ui32(v465) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	v434 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v434
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))))
	v437 = int32(63)
	v438 = v436 & v437
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v438
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))))
	v448 = v440<<(uint(int32(2))%32)&int32(60) | int32(base.Ui32(v445)>>(uint(int32(6))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v448
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))))
	v453 = int32(4)
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))))
	v458 = v450&v437<<(uint(v453)%32) | int32(base.Ui32(v455)>>(uint(v453)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v458
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))))
	v462 = int32(base.Ui32(v460) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))) = uint8(v462)
	v465 = v438
	v467 = v448
	v468 = v458
	v469 = v434
	goto L68
L70:
	;
	v396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 2))))
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))))
	v402 = v396 | v397&int32(15)<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v402
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 3, 1))))
	v405 = int32(4)
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))))
	v412 = v404<<(uint(v405)%32)&int32(48) | int32(base.Ui32(v409)>>(uint(v405)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v412
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 3, 1))))
	v415 = int32(2)
	v416 = int32(base.Ui32(v414) >> (uint(v415) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v416
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 5, 1))))
	v424 = v418 | v419&int32(3)<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v424
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 5, 1))))
	v430 = int32(base.Ui32(v426)>>(uint(v415)%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))) = uint8(v430)
	v465 = v412
	v467 = v416
	v468 = v424
	v469 = base.B2i32(base.Ui32(int32(999999)) < base.Ui32(v402))
	goto L68
L71:
	;
	if base.Ui32(int32(59)) < base.Ui32(v467) {
		goto L67
	} else {
		goto L72
	}
L72:
	;
	if base.Ui32(int32(838)) < base.Ui32(v468) {
		goto L67
	} else {
		goto L73
	}
L73:
	;
	v476 = int32(0)
	if v469 == v476 {
		v490 = v476
		goto L66
	} else {
		goto L74
	}
L74:
	;
	goto L67
}
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v46 int32
	_ = v46
	if l3 != 0 {
		v11 = l3
	} else {
		v11 = int32(128)
	}
	if l1 == int32(0) {
		v23 = l2
		v24 = int32(1)
	} else {
		v16 = F_strlen(m, l1)
		mBase = m.M
		v18 = v16 + int32(1)
		if base.Ui32(l2) <= base.Ui32(v18) {
			v23 = l2
			v24 = v18
		} else {
			v20 = v11 + v16
			v21 = base.I32_rem_u_s(v20, v11)
			v23 = v20 - v21
			v24 = v18
		}
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895540, 0, 4)))
	if v23 != 0 {
		v28 = v23
	} else {
		v28 = v11
	}
	v30 = F_my_malloc(m, v28, int32(16))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v30
		if v30 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24 - int32(1)
			if l1 == int32(0) {
			} else {
				if v24 == int32(0) {
				} else {
					base.MemoryCopy(m, v30, l1, v24)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
			v46 = int32(0)
		} else {
			v46 = int32(1)
		}
		return v46
	}
}
