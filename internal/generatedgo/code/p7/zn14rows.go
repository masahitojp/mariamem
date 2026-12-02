package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Rows_log_event15do_add_row_dataEPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	if l2 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		if base.Ui32(v10-v11) <= base.Ui32(l2) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v15 = v11 - v14
			v20 = (l2 + v15 + int32(1023)) & int32(-1024)
			v22 = F_my_realloc(m, v14, v20, int32(80))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					return int32(128)
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					if v30 == v22 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
						v36 = v32
						v37 = v30
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v22
						v34 = v15 + v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v34
						v36 = v34
						v37 = v22
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v37 + v20
					v40 = v36
					if l2 != 0 {
						base.MemoryCopy(m, v40, l1, l2)
					} else {
					}
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v47 + l2
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v56 + int32(1)
					return int32(0)
				}
			}
		} else {
			v40 = v11
			if l2 != 0 {
				base.MemoryCopy(m, v40, l1, l2)
			} else {
			}
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v47 + l2
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v56 + int32(1)
			return int32(0)
		}
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v56 + int32(1)
		return int32(0)
	}
}
func F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = l0 + int32(72)
	v18 = v13 + int32(6)
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))))
	if base.Ui64(v19) <= base.Ui64(int64(250)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v19)
		v47 = v13 + int32(7)
	} else {
		if base.Ui64(v19) <= base.Ui64(int64(65535)) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 2))) = uint16(v19)
			v28 = int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v28)
			v47 = v13 + int32(9)
		} else {
			if base.Ui64(v19) <= base.Ui64(int64(16777215)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 2))) = uint16(v19)
				v35 = int32(253)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v35)
				v38 = int64(base.Ui64(v19) >> (uint(int64(16)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v38)
				v47 = v13 + int32(10)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 8))) = v19
				v43 = int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v43)
				v47 = v13 + int32(15)
			}
		}
	}
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v52 = int32(base.Ui32(v48+int32(7)) >> (uint(int32(3)) % 32))
	if v13+int32(6) == v47 {
		v60 = v13 - (v52+int32(15))&int32(1073741808)
		m.G0 = v60
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
		v67 = int32(base.Ui32(v63+int32(7)) >> (uint(int32(3)) % 32))
		if v67 != 0 {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			base.MemoryCopy(m, v60, v68, v67)
		} else {
		}
		v114 = v60
		v118 = int32(0)
		if v52 == v118 {
			v141 = v114
			v146 = v118
			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
			v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v150 = m.ExcPending
			if v150 != 0 {
				return int32(0)
			} else {
				if v149 != int32(31) {
					v188 = v146
					m.G0 = v13 + int32(16)
					return v188
				} else {
					v154 = l0 + int32(104)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
					v160 = int32(base.Ui32(v156+int32(7)) >> (uint(int32(3)) % 32))
					if v160 != 0 {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
						base.MemoryCopy(m, v141, v161, v160)
					} else {
					}
					if v146 != 0 {
						v188 = int32(1)
						m.G0 = v13 + int32(16)
						return v188
					} else {
						if v52 == int32(0) {
							v188 = int32(0)
							m.G0 = v13 + int32(16)
							return v188
						} else {
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							if v167 != 0 {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
								v169 = F_crc32_z(m, v168, v141, v52)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v169
							} else {
							}
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v172 = int32(1)
							v174 = l1 + v171>>(uint(v172)%32)
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v171&v172 != 0 {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v175)), 0, 4)))
								v181 = v180
							} else {
								v181 = v175
							}
							v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v174, v141, v52)
							mBase = m.M
							v183 = m.ExcPending
							if v183 != 0 {
								return int32(0)
							} else {
								v188 = base.B2i32(v182 != int32(0))
								m.G0 = v13 + int32(16)
								return v188
							}
						}
					}
				}
			}
		} else {
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v121 != 0 {
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v123 = F_crc32_z(m, v122, v114, v52)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v123
			} else {
			}
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v127 = int32(1)
			v129 = l1 + v126>>(uint(v127)%32)
			if v126&v127 != 0 {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v125)), 0, 4)))
				v135 = v134
			} else {
				v135 = v125
			}
			v136 = m.T0[v135].(func(*base.Module, int32, int32, int32) int32)(m, v129, v114, v52)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				return int32(0)
			} else {
				v141 = v114
				v146 = base.B2i32(v136 != int32(0))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
				v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v150 = m.ExcPending
				if v150 != 0 {
					return int32(0)
				} else {
					if v149 != int32(31) {
						v188 = v146
						m.G0 = v13 + int32(16)
						return v188
					} else {
						v154 = l0 + int32(104)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
						v160 = int32(base.Ui32(v156+int32(7)) >> (uint(int32(3)) % 32))
						if v160 != 0 {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
							base.MemoryCopy(m, v141, v161, v160)
						} else {
						}
						if v146 != 0 {
							v188 = int32(1)
							m.G0 = v13 + int32(16)
							return v188
						} else {
							if v52 == int32(0) {
								v188 = int32(0)
								m.G0 = v13 + int32(16)
								return v188
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								if v167 != 0 {
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
									v169 = F_crc32_z(m, v168, v141, v52)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v169
								} else {
								}
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v172 = int32(1)
								v174 = l1 + v171>>(uint(v172)%32)
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v171&v172 != 0 {
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v175)), 0, 4)))
									v181 = v180
								} else {
									v181 = v175
								}
								v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v174, v141, v52)
								mBase = m.M
								v183 = m.ExcPending
								if v183 != 0 {
									return int32(0)
								} else {
									v188 = base.B2i32(v182 != int32(0))
									m.G0 = v13 + int32(16)
									return v188
								}
							}
						}
					}
				}
			}
		}
	} else {
		v72 = v47 - (v13 + int32(6))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v73 != 0 {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v77 = F_crc32_z(m, v74, v13+int32(6), v72)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v77
		} else {
		}
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v81 = int32(1)
		v83 = l1 + v80>>(uint(v81)%32)
		if v80&v81 != 0 {
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v79)), 0, 4)))
			v91 = v90
		} else {
			v91 = v79
		}
		v92 = m.T0[v91].(func(*base.Module, int32, int32, int32) int32)(m, v83, v13+int32(6), v72)
		mBase = m.M
		v95 = m.ExcPending
		if v95 != 0 {
			return int32(0)
		} else {
			v100 = v13 - (v52+int32(15))&int32(1073741808)
			m.G0 = v100
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
			v107 = int32(base.Ui32(v103+int32(7)) >> (uint(int32(3)) % 32))
			if v107 != 0 {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				base.MemoryCopy(m, v100, v108, v107)
			} else {
			}
			if v92 == int32(0) {
				v114 = v100
				v118 = int32(0)
				if v52 == v118 {
					v141 = v114
					v146 = v118
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
					v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v150 = m.ExcPending
					if v150 != 0 {
						return int32(0)
					} else {
						if v149 != int32(31) {
							v188 = v146
							m.G0 = v13 + int32(16)
							return v188
						} else {
							v154 = l0 + int32(104)
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
							v160 = int32(base.Ui32(v156+int32(7)) >> (uint(int32(3)) % 32))
							if v160 != 0 {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
								base.MemoryCopy(m, v141, v161, v160)
							} else {
							}
							if v146 != 0 {
								v188 = int32(1)
								m.G0 = v13 + int32(16)
								return v188
							} else {
								if v52 == int32(0) {
									v188 = int32(0)
									m.G0 = v13 + int32(16)
									return v188
								} else {
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									if v167 != 0 {
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
										v169 = F_crc32_z(m, v168, v141, v52)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v169
									} else {
									}
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v172 = int32(1)
									v174 = l1 + v171>>(uint(v172)%32)
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v171&v172 != 0 {
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v175)), 0, 4)))
										v181 = v180
									} else {
										v181 = v175
									}
									v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v174, v141, v52)
									mBase = m.M
									v183 = m.ExcPending
									if v183 != 0 {
										return int32(0)
									} else {
										v188 = base.B2i32(v182 != int32(0))
										m.G0 = v13 + int32(16)
										return v188
									}
								}
							}
						}
					}
				} else {
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v121 != 0 {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						v123 = F_crc32_z(m, v122, v114, v52)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v123
					} else {
					}
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v127 = int32(1)
					v129 = l1 + v126>>(uint(v127)%32)
					if v126&v127 != 0 {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v125)), 0, 4)))
						v135 = v134
					} else {
						v135 = v125
					}
					v136 = m.T0[v135].(func(*base.Module, int32, int32, int32) int32)(m, v129, v114, v52)
					mBase = m.M
					v137 = m.ExcPending
					if v137 != 0 {
						return int32(0)
					} else {
						v141 = v114
						v146 = base.B2i32(v136 != int32(0))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
						v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							if v149 != int32(31) {
								v188 = v146
								m.G0 = v13 + int32(16)
								return v188
							} else {
								v154 = l0 + int32(104)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
								v160 = int32(base.Ui32(v156+int32(7)) >> (uint(int32(3)) % 32))
								if v160 != 0 {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
									base.MemoryCopy(m, v141, v161, v160)
								} else {
								}
								if v146 != 0 {
									v188 = int32(1)
									m.G0 = v13 + int32(16)
									return v188
								} else {
									if v52 == int32(0) {
										v188 = int32(0)
										m.G0 = v13 + int32(16)
										return v188
									} else {
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										if v167 != 0 {
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
											v169 = F_crc32_z(m, v168, v141, v52)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v169
										} else {
										}
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v172 = int32(1)
										v174 = l1 + v171>>(uint(v172)%32)
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v171&v172 != 0 {
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v175)), 0, 4)))
											v181 = v180
										} else {
											v181 = v175
										}
										v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v174, v141, v52)
										mBase = m.M
										v183 = m.ExcPending
										if v183 != 0 {
											return int32(0)
										} else {
											v188 = base.B2i32(v182 != int32(0))
											m.G0 = v13 + int32(16)
											return v188
										}
									}
								}
							}
						}
					}
				}
			} else {
				v141 = v100
				v146 = int32(1)
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
				v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v150 = m.ExcPending
				if v150 != 0 {
					return int32(0)
				} else {
					if v149 != int32(31) {
						v188 = v146
						m.G0 = v13 + int32(16)
						return v188
					} else {
						v154 = l0 + int32(104)
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
						v160 = int32(base.Ui32(v156+int32(7)) >> (uint(int32(3)) % 32))
						if v160 != 0 {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
							base.MemoryCopy(m, v141, v161, v160)
						} else {
						}
						if v146 != 0 {
							v188 = int32(1)
							m.G0 = v13 + int32(16)
							return v188
						} else {
							if v52 == int32(0) {
								v188 = int32(0)
								m.G0 = v13 + int32(16)
								return v188
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								if v167 != 0 {
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
									v169 = F_crc32_z(m, v168, v141, v52)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v169
								} else {
								}
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v172 = int32(1)
								v174 = l1 + v171>>(uint(v172)%32)
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v171&v172 != 0 {
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v175)), 0, 4)))
									v181 = v180
								} else {
									v181 = v175
								}
								v182 = m.T0[v181].(func(*base.Module, int32, int32, int32) int32)(m, v174, v141, v52)
								mBase = m.M
								v183 = m.ExcPending
								if v183 != 0 {
									return int32(0)
								} else {
									v188 = base.B2i32(v182 != int32(0))
									m.G0 = v13 + int32(16)
									return v188
								}
							}
						}
					}
				}
			}
		}
	}
}
