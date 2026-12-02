package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20sp_instr_jump_if_not18adjust_sql_commandEP3LEX(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(162)
	return
}
func F__ZN20sp_instr_jump_if_not5printEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	v6 = l1 + int32(4)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v10 = F__ZN13Binary_string11realloc_rawEm(m, v6, v7+int32(63))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		if v10 == int32(0) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v7+int32(62))), 0, 1))) = uint8(v18)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			base.MemoryCopy(m, v25+v26, int32(8916334), int32(13))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v29 + int32(12)
			v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v36 = v34 + v35
			v38 = F_longlong10_to_str(m, v32, v36, int32(10))
			mBase = m.M
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v38 - v36 + v40
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v46 = int32(40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v44)), 0, 1))) = uint8(v46)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v48 + int32(1)
			v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v56 = v54 + v55
			v58 = F_longlong10_to_str(m, v52, v56, int32(10))
			mBase = m.M
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v58 - v56 + v60
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			base.MemoryCopy(m, v68+v69, int32(8929319), int32(3))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v72 + int32(2)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 296, 4)))
			m.T0[v78].(func(*base.Module, int32, int32, int32))(m, v75, l1, int32(128))
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN20sp_instr_jump_if_not8opt_markEP7sp_headP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
	if base.Ui32(v15) <= base.Ui32(v14) {
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v78, l2)
		mBase = m.M
		v80 = m.ExcPending
		if v80 != 0 {
			return int32(0)
		} else {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
			if base.Ui32(v82) <= base.Ui32(v81) {
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
				mBase = m.M
				v145 = m.ExcPending
				if v145 != 0 {
					return int32(0)
				} else {
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					m.G0 = v10 + int32(16)
					return v146 + int32(1)
				}
			} else {
				v85 = l1 + int32(2348)
				v87 = v10 + int32(12)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
				if base.Ui32(v89) <= base.Ui32(v81) {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
					if v91 == int32(0) {
					} else {
						base.MemoryFill(m, v87, int32(0), v91)
					}
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
					if v96 == int32(0) {
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
						base.MemoryCopy(m, v87, v99+v81*v96, v96)
					}
				}
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				if v107 == int32(0) {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						m.G0 = v10 + int32(16)
						return v146 + int32(1)
					}
				} else {
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 40, 4)))
					v112 = m.T0[v111].(func(*base.Module, int32, int32, int32) int32)(m, v107, l1, l0)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v112
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
						if base.Ui32(v112) < base.Ui32(v115) {
							v118 = v10 + int32(12)
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
							if base.Ui32(v120) <= base.Ui32(v112) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								if v122 == int32(0) {
								} else {
									base.MemoryFill(m, v118, int32(0), v122)
								}
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								if v127 == int32(0) {
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
									base.MemoryCopy(m, v118, v130+v112*v127, v127)
								}
							}
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v139 = v138
						} else {
							v139 = v4
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v139
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							m.G0 = v10 + int32(16)
							return v146 + int32(1)
						}
					}
				}
			}
		}
	} else {
		v18 = l1 + int32(2348)
		v20 = v10 + int32(12)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
		if base.Ui32(v22) <= base.Ui32(v14) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
			if v24 == int32(0) {
			} else {
				base.MemoryFill(m, v20, int32(0), v24)
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
			if v29 == int32(0) {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				base.MemoryCopy(m, v20, v32+v14*v29, v29)
			}
		}
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		if v40 == int32(0) {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v78, l2)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
				if base.Ui32(v82) <= base.Ui32(v81) {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						m.G0 = v10 + int32(16)
						return v146 + int32(1)
					}
				} else {
					v85 = l1 + int32(2348)
					v87 = v10 + int32(12)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
					if base.Ui32(v89) <= base.Ui32(v81) {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
						if v91 == int32(0) {
						} else {
							base.MemoryFill(m, v87, int32(0), v91)
						}
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
						if v96 == int32(0) {
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
							base.MemoryCopy(m, v87, v99+v81*v96, v96)
						}
					}
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					if v107 == int32(0) {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							m.G0 = v10 + int32(16)
							return v146 + int32(1)
						}
					} else {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 40, 4)))
						v112 = m.T0[v111].(func(*base.Module, int32, int32, int32) int32)(m, v107, l1, l0)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v112
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
							if base.Ui32(v112) < base.Ui32(v115) {
								v118 = v10 + int32(12)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
								if base.Ui32(v120) <= base.Ui32(v112) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
									if v122 == int32(0) {
									} else {
										base.MemoryFill(m, v118, int32(0), v122)
									}
								} else {
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
									if v127 == int32(0) {
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
										base.MemoryCopy(m, v118, v130+v112*v127, v127)
									}
								}
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v139 = v138
							} else {
								v139 = v4
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v139
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								m.G0 = v10 + int32(16)
								return v146 + int32(1)
							}
						}
					}
				}
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, v40, l1, l0)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v45
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
				if base.Ui32(v45) < base.Ui32(v50) {
					v53 = v10 + int32(12)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
					if base.Ui32(v55) <= base.Ui32(v45) {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
						if v57 == int32(0) {
						} else {
							base.MemoryFill(m, v53, int32(0), v57)
						}
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
						if v62 == int32(0) {
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
							base.MemoryCopy(m, v53, v65+v45*v62, v62)
						}
					}
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v74 = v73
				} else {
					v74 = v4
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v74
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v78, l2)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
					if base.Ui32(v82) <= base.Ui32(v81) {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							m.G0 = v10 + int32(16)
							return v146 + int32(1)
						}
					} else {
						v85 = l1 + int32(2348)
						v87 = v10 + int32(12)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
						if base.Ui32(v89) <= base.Ui32(v81) {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
							if v91 == int32(0) {
							} else {
								base.MemoryFill(m, v87, int32(0), v91)
							}
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
							if v96 == int32(0) {
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
								base.MemoryCopy(m, v87, v99+v81*v96, v96)
							}
						}
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v107 == int32(0) {
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								m.G0 = v10 + int32(16)
								return v146 + int32(1)
							}
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 40, 4)))
							v112 = m.T0[v111].(func(*base.Module, int32, int32, int32) int32)(m, v107, l1, l0)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v112
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
								if base.Ui32(v112) < base.Ui32(v115) {
									v118 = v10 + int32(12)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
									if base.Ui32(v120) <= base.Ui32(v112) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
										if v122 == int32(0) {
										} else {
											base.MemoryFill(m, v118, int32(0), v122)
										}
									} else {
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
										if v127 == int32(0) {
										} else {
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
											base.MemoryCopy(m, v118, v130+v112*v127, v127)
										}
									}
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v139 = v138
								} else {
									v139 = v4
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v139
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
								F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m, l1, v143, l2)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									m.G0 = v10 + int32(16)
									return v146 + int32(1)
								}
							}
						}
					}
				}
			}
		}
	}
}
