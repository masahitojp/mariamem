package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(42))), 0, 2))))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 2))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
	v24 = int32(6)
	v25 = base.AtomicLoad32_16u(m, l0, v24)
	v27 = l2 - int32(3)
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v30 = base.AtomicLoad32_16u(m, l0, v24)
	v32 = v30 & int32(7)
	if v32 == int32(0) {
		v69 = base.AtomicLoad32_16u(m, l0, int32(6))
		if v69&int32(8) != 0 {
			if l3 == int32(0) {
				v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return int32(0)
				} else {
					if v133 != 0 {
						return int32(0)
					} else {
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
						v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
						v145 = int32(6)
						v146 = base.AtomicLoad32_16u(m, l0, v145)
						v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
						v149 = base.AtomicLoad32_16u(m, l0, v145)
						v151 = v149 & int32(7)
						v157 = int32(8)
						v164 = int32(2)
						if v143&int32(64) != 0 {
							v171 = int32(15)
						} else {
							v171 = v164
						}
						if v144 != 0 {
							v172 = v145
						} else {
							v172 = v171
						}
						v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
						if l3 != 0 {
							v181 = v178 + int32(2)
						} else {
							v181 = v178
						}
						return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
					}
				}
			} else {
				v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 2))))
				if v77 != 0 {
					v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return int32(0)
					} else {
						if v133 != 0 {
							return int32(0)
						} else {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
							v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
							v145 = int32(6)
							v146 = base.AtomicLoad32_16u(m, l0, v145)
							v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
							v149 = base.AtomicLoad32_16u(m, l0, v145)
							v151 = v149 & int32(7)
							v157 = int32(8)
							v164 = int32(2)
							if v143&int32(64) != 0 {
								v171 = int32(15)
							} else {
								v171 = v164
							}
							if v144 != 0 {
								v172 = v145
							} else {
								v172 = v171
							}
							v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
							if l3 != 0 {
								v181 = v178 + int32(2)
							} else {
								v181 = v178
							}
							return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
						}
					}
				} else {
					v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
					v81 = int32(8)
					v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
					if int32(0) <= v88 {
						v91 = int32(-125)
					} else {
						v91 = int32(-120)
					}
					v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(46))), 0, 2))))
					v96 = int32(8)
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
					if v107 == int32(0) {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
						v128 = v111
					} else {
						v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(144), 4)))))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
						v116 = v115 - v113
						v117 = int32(100)
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
						v123 = base.I32_div_u_s((v117-v119)*v115, v117)
						if base.Ui32(v123) < base.Ui32(v116) {
							v125 = v116
						} else {
							v125 = v123
						}
						v128 = v125
					}
					if base.Ui32(l2+(v80<<(uint(v81)%32)|int32(base.Ui32(v80)>>(uint(v81)%32))+v91-(v95<<(uint(v96)%32)|int32(base.Ui32(v95)>>(uint(v96)%32))))&int32(65535)) < base.Ui32(v128) {
						v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							if v133 != 0 {
								return int32(0)
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
								v145 = int32(6)
								v146 = base.AtomicLoad32_16u(m, l0, v145)
								v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
								v149 = base.AtomicLoad32_16u(m, l0, v145)
								v151 = v149 & int32(7)
								v157 = int32(8)
								v164 = int32(2)
								if v143&int32(64) != 0 {
									v171 = int32(15)
								} else {
									v171 = v164
								}
								if v144 != 0 {
									v172 = v145
								} else {
									v172 = v171
								}
								v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
								if l3 != 0 {
									v181 = v178 + int32(2)
								} else {
									v181 = v178
								}
								return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
							}
						}
					} else {
						return int32(0)
					}
				}
			}
		} else {
			v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 46, 2))))
			if v72 != 0 {
				if l3 == int32(0) {
					v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return int32(0)
					} else {
						if v133 != 0 {
							return int32(0)
						} else {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
							v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
							v145 = int32(6)
							v146 = base.AtomicLoad32_16u(m, l0, v145)
							v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
							v149 = base.AtomicLoad32_16u(m, l0, v145)
							v151 = v149 & int32(7)
							v157 = int32(8)
							v164 = int32(2)
							if v143&int32(64) != 0 {
								v171 = int32(15)
							} else {
								v171 = v164
							}
							if v144 != 0 {
								v172 = v145
							} else {
								v172 = v171
							}
							v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
							if l3 != 0 {
								v181 = v178 + int32(2)
							} else {
								v181 = v178
							}
							return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
						}
					}
				} else {
					v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 2))))
					if v77 != 0 {
						v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							if v133 != 0 {
								return int32(0)
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
								v145 = int32(6)
								v146 = base.AtomicLoad32_16u(m, l0, v145)
								v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
								v149 = base.AtomicLoad32_16u(m, l0, v145)
								v151 = v149 & int32(7)
								v157 = int32(8)
								v164 = int32(2)
								if v143&int32(64) != 0 {
									v171 = int32(15)
								} else {
									v171 = v164
								}
								if v144 != 0 {
									v172 = v145
								} else {
									v172 = v171
								}
								v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
								if l3 != 0 {
									v181 = v178 + int32(2)
								} else {
									v181 = v178
								}
								return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
							}
						}
					} else {
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
						v81 = int32(8)
						v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
						if int32(0) <= v88 {
							v91 = int32(-125)
						} else {
							v91 = int32(-120)
						}
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(46))), 0, 2))))
						v96 = int32(8)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
						if v107 == int32(0) {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
							v128 = v111
						} else {
							v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(144), 4)))))
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
							v116 = v115 - v113
							v117 = int32(100)
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
							v123 = base.I32_div_u_s((v117-v119)*v115, v117)
							if base.Ui32(v123) < base.Ui32(v116) {
								v125 = v116
							} else {
								v125 = v123
							}
							v128 = v125
						}
						if base.Ui32(l2+(v80<<(uint(v81)%32)|int32(base.Ui32(v80)>>(uint(v81)%32))+v91-(v95<<(uint(v96)%32)|int32(base.Ui32(v95)>>(uint(v96)%32))))&int32(65535)) < base.Ui32(v128) {
							v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								if v133 != 0 {
									return int32(0)
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
									v145 = int32(6)
									v146 = base.AtomicLoad32_16u(m, l0, v145)
									v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
									v149 = base.AtomicLoad32_16u(m, l0, v145)
									v151 = v149 & int32(7)
									v157 = int32(8)
									v164 = int32(2)
									if v143&int32(64) != 0 {
										v171 = int32(15)
									} else {
										v171 = v164
									}
									if v144 != 0 {
										v172 = v145
									} else {
										v172 = v171
									}
									v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
									if l3 != 0 {
										v181 = v178 + int32(2)
									} else {
										v181 = v178
									}
									return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
								}
							}
						} else {
							return int32(0)
						}
					}
				}
			} else {
				return int32(0)
			}
		}
	} else {
		v36 = int32(8)
		v43 = int32(2)
		if v20&int32(64) != 0 {
			v50 = int32(15)
		} else {
			v50 = v43
		}
		if v21 != 0 {
			v51 = int32(6)
		} else {
			v51 = v50
		}
		v57 = ((v18<<(uint(v36)%32)|int32(base.Ui32(v18)>>(uint(v36)%32)))&int32(32767)-v43)*v51 + int32(base.Ui32(v25)>>(uint(int32(6))%32))*int32(20)
		if l3 != 0 {
			v60 = v57 + int32(2)
		} else {
			v60 = v57
		}
		if base.Ui32(int32(512)<<(uint(v32)%32)) <= base.Ui32(v27+v28+v60) {
			v69 = base.AtomicLoad32_16u(m, l0, int32(6))
			if v69&int32(8) != 0 {
				if l3 == int32(0) {
					v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return int32(0)
					} else {
						if v133 != 0 {
							return int32(0)
						} else {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
							v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
							v145 = int32(6)
							v146 = base.AtomicLoad32_16u(m, l0, v145)
							v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
							v149 = base.AtomicLoad32_16u(m, l0, v145)
							v151 = v149 & int32(7)
							v157 = int32(8)
							v164 = int32(2)
							if v143&int32(64) != 0 {
								v171 = int32(15)
							} else {
								v171 = v164
							}
							if v144 != 0 {
								v172 = v145
							} else {
								v172 = v171
							}
							v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
							if l3 != 0 {
								v181 = v178 + int32(2)
							} else {
								v181 = v178
							}
							return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
						}
					}
				} else {
					v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 2))))
					if v77 != 0 {
						v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							if v133 != 0 {
								return int32(0)
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
								v145 = int32(6)
								v146 = base.AtomicLoad32_16u(m, l0, v145)
								v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
								v149 = base.AtomicLoad32_16u(m, l0, v145)
								v151 = v149 & int32(7)
								v157 = int32(8)
								v164 = int32(2)
								if v143&int32(64) != 0 {
									v171 = int32(15)
								} else {
									v171 = v164
								}
								if v144 != 0 {
									v172 = v145
								} else {
									v172 = v171
								}
								v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
								if l3 != 0 {
									v181 = v178 + int32(2)
								} else {
									v181 = v178
								}
								return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
							}
						}
					} else {
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
						v81 = int32(8)
						v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
						if int32(0) <= v88 {
							v91 = int32(-125)
						} else {
							v91 = int32(-120)
						}
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(46))), 0, 2))))
						v96 = int32(8)
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
						if v107 == int32(0) {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
							v128 = v111
						} else {
							v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(144), 4)))))
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
							v116 = v115 - v113
							v117 = int32(100)
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
							v123 = base.I32_div_u_s((v117-v119)*v115, v117)
							if base.Ui32(v123) < base.Ui32(v116) {
								v125 = v116
							} else {
								v125 = v123
							}
							v128 = v125
						}
						if base.Ui32(l2+(v80<<(uint(v81)%32)|int32(base.Ui32(v80)>>(uint(v81)%32))+v91-(v95<<(uint(v96)%32)|int32(base.Ui32(v95)>>(uint(v96)%32))))&int32(65535)) < base.Ui32(v128) {
							v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								if v133 != 0 {
									return int32(0)
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
									v145 = int32(6)
									v146 = base.AtomicLoad32_16u(m, l0, v145)
									v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
									v149 = base.AtomicLoad32_16u(m, l0, v145)
									v151 = v149 & int32(7)
									v157 = int32(8)
									v164 = int32(2)
									if v143&int32(64) != 0 {
										v171 = int32(15)
									} else {
										v171 = v164
									}
									if v144 != 0 {
										v172 = v145
									} else {
										v172 = v171
									}
									v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
									if l3 != 0 {
										v181 = v178 + int32(2)
									} else {
										v181 = v178
									}
									return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
								}
							}
						} else {
							return int32(0)
						}
					}
				}
			} else {
				v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 46, 2))))
				if v72 != 0 {
					if l3 == int32(0) {
						v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							if v133 != 0 {
								return int32(0)
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
								v145 = int32(6)
								v146 = base.AtomicLoad32_16u(m, l0, v145)
								v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
								v149 = base.AtomicLoad32_16u(m, l0, v145)
								v151 = v149 & int32(7)
								v157 = int32(8)
								v164 = int32(2)
								if v143&int32(64) != 0 {
									v171 = int32(15)
								} else {
									v171 = v164
								}
								if v144 != 0 {
									v172 = v145
								} else {
									v172 = v171
								}
								v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
								if l3 != 0 {
									v181 = v178 + int32(2)
								} else {
									v181 = v178
								}
								return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
							}
						}
					} else {
						v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 2))))
						if v77 != 0 {
							v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								if v133 != 0 {
									return int32(0)
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
									v145 = int32(6)
									v146 = base.AtomicLoad32_16u(m, l0, v145)
									v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
									v149 = base.AtomicLoad32_16u(m, l0, v145)
									v151 = v149 & int32(7)
									v157 = int32(8)
									v164 = int32(2)
									if v143&int32(64) != 0 {
										v171 = int32(15)
									} else {
										v171 = v164
									}
									if v144 != 0 {
										v172 = v145
									} else {
										v172 = v171
									}
									v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
									if l3 != 0 {
										v181 = v178 + int32(2)
									} else {
										v181 = v178
									}
									return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
								}
							}
						} else {
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
							v81 = int32(8)
							v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
							if int32(0) <= v88 {
								v91 = int32(-125)
							} else {
								v91 = int32(-120)
							}
							v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(46))), 0, 2))))
							v96 = int32(8)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739776, 0, 4)))
							if v107 == int32(0) {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v128 = v111
							} else {
								v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(144), 4)))))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v116 = v115 - v113
								v117 = int32(100)
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739780, 0, 4)))
								v123 = base.I32_div_u_s((v117-v119)*v115, v117)
								if base.Ui32(v123) < base.Ui32(v116) {
									v125 = v116
								} else {
									v125 = v123
								}
								v128 = v125
							}
							if base.Ui32(l2+(v80<<(uint(v81)%32)|int32(base.Ui32(v80)>>(uint(v81)%32))+v91-(v95<<(uint(v96)%32)|int32(base.Ui32(v95)>>(uint(v96)%32))))&int32(65535)) < base.Ui32(v128) {
								v133 = F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m, l1, l4)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									if v133 != 0 {
										return int32(0)
									} else {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(42))), 0, 2))))
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 2))))
										v145 = int32(6)
										v146 = base.AtomicLoad32_16u(m, l0, v145)
										v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
										v149 = base.AtomicLoad32_16u(m, l0, v145)
										v151 = v149 & int32(7)
										v157 = int32(8)
										v164 = int32(2)
										if v143&int32(64) != 0 {
											v171 = int32(15)
										} else {
											v171 = v164
										}
										if v144 != 0 {
											v172 = v145
										} else {
											v172 = v171
										}
										v178 = ((v142<<(uint(v157)%32)|int32(base.Ui32(v142)>>(uint(v157)%32)))&int32(32767)-v164)*v172 + int32(base.Ui32(v146)>>(uint(int32(6))%32))*int32(20)
										if l3 != 0 {
											v181 = v178 + int32(2)
										} else {
											v181 = v178
										}
										return base.B2i32(v151 != int32(0)) & base.B2i32(base.Ui32(v27+v147+v181) < base.Ui32(int32(512)<<(uint(v151)%32)))
									}
								}
							} else {
								return int32(0)
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		} else {
			return int32(1)
		}
	}
}
func F__Z29fts_query_expansion_fetch_docPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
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
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v217 int32
	_ = v217
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(192)
	m.G0 = v11
	v16 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v3, int32(32), v3)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = int32(0)
	v35, v35__h = 0x0, 0x0
	v36 = int32(24)
	base.Simd_p_v128_store(m, v11, v36, v35, v35__h)
	base.Simd_p_v128_store(m, v11, int32(8), v35, v35__h)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
	v45 = v43 + int32(16)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36)), 0, 4)))
	if base.Ui32(v48) < base.Ui32(v45) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	return int32(0)
L3:
	;
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v32 = v23
	goto L1
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16
	v32 = v16
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = int32(12399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = int32(12400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(12401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v68
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v82 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v51 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v16, int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L11
	}
L9:
	;
	v60 = v32
	v61 = v45
	v62 = v43
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(36))), 0, 4))) = v61
	v68 = v60 + v62
	goto L7
L11:
	;
	if v51 == int32(0) {
		v68 = v3
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(36))), 0, 4)))
	v60 = v51
	v61 = v57 + int32(16)
	v62 = v57
	goto L10
L13:
	;
	F__ZN2ib5fatalD2Ev(m, v113)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L2
	} else {
		goto L60
	}
L14:
	;
	v83 = int32(0)
	v87 = v82
	v89 = v81
	v91 = v83
	v92 = v83
	goto L17
L15:
	;
	v174 = v81
	v178 = v81
	goto L16
L16:
	;
	if v178 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
	if v93 == int32(-1) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v174 = v166
	v178 = v169
	goto L16
L19:
	;
	goto L18
L20:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(8))), 0, 4)))
	if v98 != 0 {
		v87 = v98
		goto L17
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v89 != 0 {
		v131 = v89
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v166 = v89
	goto L19
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v131
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 1))))
	if v133&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L25:
	;
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 26, 2))))
	v101 = v99 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 4))) = v101
	v104 = F_get_charset(m, v101, int32(16))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	if v104 != 0 {
		v131 = v104
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v107 = v11 + int32(44)
	base.MemoryFill(m, v107, int32(0), int32(140))
	v113 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v107)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 188, 4))) = int32(8919445)
	goto L29
L29:
	;
	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v113, v11+int32(188))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZN2ib5fatalD2Ev(m, v113)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v11+int32(184))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	goto L13
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(8))), 0, 4)))
	if v138 != 0 {
		v87 = v138
		v89 = v131
		goto L17
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v93
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v92 == v139 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v166 = v131
	goto L19
L39:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(8))), 0, 4)))
	if v158 != 0 {
		v87 = v158
		v89 = v131
		v91 = v93 + v91 + base.B2i32(v158 != int32(0))
		v92 = v92 + int32(1)
		goto L17
	} else {
		goto L45
	}
L40:
	;
	F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m, v11+int32(8), l1, v144)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L2
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser(m, v11+int32(8), v91, l1, v144)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L2
	} else {
		goto L44
	}
L43:
	;
	goto L39
L44:
	;
	goto L39
L45:
	;
	v166 = v131
	goto L19
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v174
	goto L48
L47:
	;
	goto L48
L48:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	if v184 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v185, v186)
	mBase = m.M
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	F___wrap_free(m, v188)
	mBase = m.M
	F___wrap_free(m, v184)
	mBase = m.M
	goto L52
L50:
	;
	goto L51
L51:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	if v191 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L51
L53:
	;
	v194 = v191
	goto L56
L54:
	;
	goto L55
L55:
	;
	m.G0 = v11 + int32(192)
	return int32(0)
L56:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v183, v194)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	if v200 != 0 {
		v194 = v200
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z29setup_transaction_participantPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458368, 0, 4)))
	if v14 == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(32)
	return v118
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v61
	v66 = int32(0)
	v67 = int32(18549512)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18549512, 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18549512, 0, 4))) = v69 + v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v69
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32))), 27458080, 4))) = l0
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	if v78 == v66 {
		v118 = v66
		goto L1
	} else {
		goto L14
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458368, 0, 4))) = v14 + int32(1)
	v61 = v14
	goto L2
L4:
	;
	v19 = v2
	v20 = int32(27458080)
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v25 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if base.Ui32(v14) < base.Ui32(int32(64)) {
		goto L3
	} else {
		goto L11
	}
L7:
	;
	v61 = v19
	goto L2
L8:
	;
	goto L9
L9:
	;
	v31 = v19 + int32(1)
	if v14 != v31 {
		v19 = v31
		v20 = v20 + int32(4)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(64)
	F__Z15sql_print_errorPKcz(m, int32(8905222), v10+int32(16))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	v118 = int32(1)
	goto L1
L14:
	;
	v81 = int32(27458372)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4)))
	v85 = v83 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4))) = v85
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468984, 0, 4)))
	if v88 == int32(0) {
		v118 = v66
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395614, 0, 1))))
	if v95 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v96 = int32(27464512)
	goto L18
L17:
	;
	v96 = int32(27468992)
	goto L18
L18:
	;
	if base.Ui32(v85) < base.Ui32(int32(3)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = int32(18558300)
	goto L21
L20:
	;
	v99 = v96
	goto L21
L21:
	;
	if v88 == v99 {
		v118 = v66
		goto L1
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458372, 0, 4))) = v83
	v105 = m.G1
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(372))), 0, 4)))
	goto L23
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v109
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v108, int32(1), int32(1105), int32(8686261), v10)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v118 = v66
	goto L1
}
