package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN16Item_func_as_wktD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Item_func_buffer11Transporter13complete_lineEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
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
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v3 == int32(0) {
		v7 = F__ZN16Item_func_buffer11Transporter8completeEv(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 != 0 {
				v87 = int32(1)
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v13 != 0 {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v14 == v13 {
						v16 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v16
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v16
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v21 == int32(1) {
							v24 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v24
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v27
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v24
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
							if v32 != v33 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v67
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
								if v35 != v36 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v67
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
									if v38 != v39 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v67
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
										if v41 != v42 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v67
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v13
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v48
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 44, 4)))
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v52 == v53 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 44, 4))) = v50
											} else {
											}
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v56
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))) = v53
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4))) = v61 - int32(1)
										}
									}
								}
							}
						}
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
				v79 = v78 + v76
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v80 + v77
				v84 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v84)
				v87 = v84
			}
			return v87
		}
	} else {
		v84 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v84)
		v87 = v84
		return v87
	}
}
func F__ZN16Item_func_buffer11Transporter9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v10 float64
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v41 float64
	_ = v41
	var v42 float64
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v4 = int32(0)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v8 != 0 {
		v53 = v4
		return v53
	} else {
		v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
		v10 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v11 == int32(0) {
			v17 = v11 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v17
			if v11 == int32(0) {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = l2
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l1
				v41 = v9
				v42 = v10
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v48 == int32(1) {
					v53 = int32(0)
					return v53
				} else {
					v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = v51
						return v53
					}
				}
			} else {
				switch v17 - int32(2) {
				case 0:
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = l2
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = l1
					v41 = v9
					v42 = v10
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v48 == int32(1) {
						v53 = int32(0)
						return v53
					} else {
						v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = v51
							return v53
						}
					}
				case 1:
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v31 = base.B2i32(v28 == int32(1))
					v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v33 != 0 {
							v53 = int32(1)
							return v53
						} else {
							v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
							v41 = v37
							v42 = v38
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v48 == int32(1) {
								v53 = int32(0)
								return v53
							} else {
								v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									return v53
								}
							}
						}
					}
				default:
					v31 = int32(0)
					v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v33 != 0 {
							v53 = int32(1)
							return v53
						} else {
							v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
							v41 = v37
							v42 = v38
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v48 == int32(1) {
								v53 = int32(0)
								return v53
							} else {
								v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									return v53
								}
							}
						}
					}
				}
			}
		} else {
			if base.F64_ne(l1, v10) != 0 {
				v17 = v11 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v17
				if v11 == int32(0) {
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = l2
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l1
					v41 = v9
					v42 = v10
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v48 == int32(1) {
						v53 = int32(0)
						return v53
					} else {
						v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = v51
							return v53
						}
					}
				} else {
					switch v17 - int32(2) {
					case 0:
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = l2
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = l1
						v41 = v9
						v42 = v10
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v48 == int32(1) {
							v53 = int32(0)
							return v53
						} else {
							v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v51
								return v53
							}
						}
					case 1:
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v31 = base.B2i32(v28 == int32(1))
						v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							if v33 != 0 {
								v53 = int32(1)
								return v53
							} else {
								v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
								v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
								v41 = v37
								v42 = v38
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if v48 == int32(1) {
									v53 = int32(0)
									return v53
								} else {
									v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v53 = v51
										return v53
									}
								}
							}
						}
					default:
						v31 = int32(0)
						v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							if v33 != 0 {
								v53 = int32(1)
								return v53
							} else {
								v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
								v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
								v41 = v37
								v42 = v38
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if v48 == int32(1) {
									v53 = int32(0)
									return v53
								} else {
									v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v53 = v51
										return v53
									}
								}
							}
						}
					}
				}
			} else {
				if base.F64_eq(l2, v9) != 0 {
					v53 = v4
					return v53
				} else {
					v17 = v11 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v17
					if v11 == int32(0) {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = l2
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l1
						v41 = v9
						v42 = v10
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v48 == int32(1) {
							v53 = int32(0)
							return v53
						} else {
							v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v51
								return v53
							}
						}
					} else {
						switch v17 - int32(2) {
						case 0:
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = l2
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = l1
							v41 = v9
							v42 = v10
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v48 == int32(1) {
								v53 = int32(0)
								return v53
							} else {
								v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									return v53
								}
							}
						case 1:
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v31 = base.B2i32(v28 == int32(1))
							v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								if v33 != 0 {
									v53 = int32(1)
									return v53
								} else {
									v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
									v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
									v41 = v37
									v42 = v38
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									if v48 == int32(1) {
										v53 = int32(0)
										return v53
									} else {
										v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											v53 = v51
											return v53
										}
									}
								}
							}
						default:
							v31 = int32(0)
							v33 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, l1, l2, v31)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								if v33 != 0 {
									v53 = int32(1)
									return v53
								} else {
									v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
									v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
									v41 = v37
									v42 = v38
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l2
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l1
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v41
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v42
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									if v48 == int32(1) {
										v53 = int32(0)
										return v53
									} else {
										v51 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, l0, l1, l2)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											v53 = v51
											return v53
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
func F__ZN16Item_func_encode7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v41, v41__h uint64
	_, _ = v41, v41__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
			return int32(0)
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
			if v18 != 0 {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v30 = F__Z19copy_if_not_allocedP6StringS0_m(m, l1, v8, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 884, 4)))
					m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v30)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = int32(0)
						v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v38
						v41, v41__h = base.Simd_p_fx945(m, l0)
						return v30
					}
				}
			} else {
				v19 = F__ZN16Item_func_encode4seedEv(m, l0)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v19 == int32(0) {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v27)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						v30 = F__Z19copy_if_not_allocedP6StringS0_m(m, l1, v8, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 884, 4)))
							m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v30)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = int32(0)
								v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v38
								v41, v41__h = base.Simd_p_fx945(m, l0)
								return v30
							}
						}
					} else {
						v23 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v23)
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_isnull20find_not_null_fieldsEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v51 int32
	_ = v51
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 236, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6&(l1^int64(-1)) != int64(0) {
			v51 = int32(0)
			return v51
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 396, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v19)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					if v23 != 0 {
						v51 = int32(0)
						return v51
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 396, 4)))
						v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v27)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 240, 4)))
							v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 2))))
							v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(base.Ui32(v35)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
							if base.I32_wrap_i64(int64(base.Ui64(v41)>>(uint(base.I64_extend_i32_u(v35))%64)))&int32(1) != 0 {
								v51 = int32(1)
							} else {
								v51 = int32(0)
							}
							return v51
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_nullif18update_used_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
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
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
	m.T0[v13].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 300, 4)))
	m.T0[v66].(func(*base.Module, int32))(m, v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L16
	}
L5:
	;
	return
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 236, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v11)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v18 | v20
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 284, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v28 = v25 & v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v30 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v36 = v33
	v37 = v30
	goto L10
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 300, 4)))
	m.T0[v41].(func(*base.Module, int32))(m, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L1
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 236, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v39)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v46 | v48
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v56 = v53 & v55
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v56)
	v61 = v37 - int32(1)
	if v61 != 0 {
		v36 = v36 + int32(4)
		v37 = v61
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 236, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int64)(m, v64)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v71 | v73
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 284, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v81 = v78 & v80
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v81)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 300, 4)))
	m.T0[v85].(func(*base.Module, int32))(m, v83)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 236, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int64)(m, v83)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v90 | v92
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 284, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v83)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v100 = v97 & v99
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v100)
	if v64 == v63 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 300, 4)))
	m.T0[v105].(func(*base.Module, int32))(m, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 236, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int64)(m, v103)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v110 | v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 284, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, v103)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	v120 = v117 & v119
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v120)
	goto L1
}
func F__ZN16Item_func_nullif4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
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
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v19 != int32(2) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
		v27 = base.B2i32(v23 == v24)
	} else {
		v27 = v17
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v16
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 408, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v34
	v38 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32) int32)(m, v29, v13+int32(16), l2, l3)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		if v38 != 0 {
			v82 = v17
			m.G0 = v13 + int32(32)
			return v82
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v16
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 408, 4)))
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v48
			v52 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, v43, v13+int32(8), l2, l3)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				if v52 != 0 {
					v82 = v17
					m.G0 = v13 + int32(32)
					return v82
				} else {
					if v27 == int32(0) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v16
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 408, 4)))
						v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v62
						v64 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32) int32)(m, v57, v13, l2, l3)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							if v64 != 0 {
								v82 = v17
								m.G0 = v13 + int32(32)
								return v82
							} else {
								v68 = int32(1)
								v70 = l0 + v15>>(uint(v68)%32)
								if v15&v68 != 0 {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v16)), 0, 4)))
									v76 = v75
								} else {
									v76 = v16
								}
								v77 = m.T0[v76].(func(*base.Module, int32, int32) int32)(m, v70, l2)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v82 = v77
									m.G0 = v13 + int32(32)
									return v82
								}
							}
						}
					} else {
						v68 = int32(1)
						v70 = l0 + v15>>(uint(v68)%32)
						if v15&v68 != 0 {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v16)), 0, 4)))
							v76 = v75
						} else {
							v76 = v16
						}
						v77 = m.T0[v76].(func(*base.Module, int32, int32) int32)(m, v70, l2)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v82 = v77
							m.G0 = v13 + int32(32)
							return v82
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_nullif5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v79 int32
	_ = v79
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l2&int32(128) != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
		m.T0[v23].(func(*base.Module, int32, int32))(m, v8+int32(4), l0)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			v28 = F__ZN6String6appendEPKcm(m, l1, v26, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v30)
				v35 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					if v40 != int32(2) {
						v43 = int32(8)
					} else {
						v43 = int32(0)
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v43)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 296, 4)))
					m.T0[v47].(func(*base.Module, int32, int32, int32))(m, v45, l1, l2)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						v50 = int32(44)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v50)
						v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 296, 4)))
							m.T0[v60].(func(*base.Module, int32, int32, int32))(m, v58, l1, l2)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								v63 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v63)
								v68 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return
								} else {
									m.G0 = v8 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		if v12 == int32(2) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
			m.T0[v23].(func(*base.Module, int32, int32))(m, v8+int32(4), l0)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v28 = F__ZN6String6appendEPKcm(m, l1, v26, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v30 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v30)
					v35 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v40 != int32(2) {
							v43 = int32(8)
						} else {
							v43 = int32(0)
						}
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v43)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 296, 4)))
						m.T0[v47].(func(*base.Module, int32, int32, int32))(m, v45, l1, l2)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							v50 = int32(44)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v50)
							v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 296, 4)))
								m.T0[v60].(func(*base.Module, int32, int32, int32))(m, v58, l1, l2)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									v63 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v63)
									v68 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return
									} else {
										m.G0 = v8 + int32(16)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if v16 != v17 {
				v72 = F__ZN6String6appendEPKcm(m, l1, int32(8920255), int32(11))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 296, 4)))
					m.T0[v77].(func(*base.Module, int32, int32, int32))(m, v75, l1, l2)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						v82 = F__ZN6String6appendEPKcm(m, l1, int32(8926616), int32(3))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 296, 4)))
							m.T0[v87].(func(*base.Module, int32, int32, int32))(m, v85, l1, l2)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return
							} else {
								v92 = F__ZN6String6appendEPKcm(m, l1, int32(8921598), int32(16))
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return
								} else {
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 296, 4)))
									m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v95, l1, l2)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return
									} else {
										v102 = F__ZN6String6appendEPKcm(m, l1, int32(8879082), int32(5))
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											return
										} else {
											m.G0 = v8 + int32(16)
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
				m.T0[v23].(func(*base.Module, int32, int32))(m, v8+int32(4), l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v28 = F__ZN6String6appendEPKcm(m, l1, v26, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v30 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v30)
						v35 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
							if v40 != int32(2) {
								v43 = int32(8)
							} else {
								v43 = int32(0)
							}
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v43)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 296, 4)))
							m.T0[v47].(func(*base.Module, int32, int32, int32))(m, v45, l1, l2)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return
							} else {
								v50 = int32(44)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v50)
								v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return
								} else {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 296, 4)))
									m.T0[v60].(func(*base.Module, int32, int32, int32))(m, v58, l1, l2)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										v63 = int32(41)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v63)
										v68 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return
										} else {
											m.G0 = v8 + int32(16)
											return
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
func F__ZN16Item_func_nullifD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16239196)
	v8 = F__ZN14Arg_comparatorD2Ev(m, l0+int32(144))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN16Item_func_or_sum4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v80
L2:
	;
	v27 = v5
	v29 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v61 = int32(1)
	v63 = l0 + v16>>(uint(v61)%32)
	if v16&v61 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v17
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 408, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v38
	v40 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, v33, v14, l2, l3)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v40 != 0 {
		v80 = int32(1)
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v47 = v29 + int32(1)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v47) < base.Ui32(v48) {
		v27 = v27 + int32(4)
		v29 = v47
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v17)), 0, 4)))
	v69 = v68
	goto L13
L12:
	;
	v69 = v17
	goto L13
L13:
	;
	v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v63, l2)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v80 = v70
	goto L1
}
func F__ZN16Item_func_secondC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16645432)
	v40 = v35 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(int64(32))%64))) != 0 {
		v45 = int32(-1)
	} else {
		v45 = base.I32_wrap_i64(v40)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v45
	return v5
}
func F__ZN16Item_func_setval7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int64
	_ = v149
	var v150 int32
	_ = v150
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v208 int64
	_ = v208
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v250 int64
	_ = v250
	var v254 int32
	_ = v254
	var v256 int64
	_ = v256
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int64
	_ = v267
	var v268 int32
	_ = v268
	var v272 int64
	_ = v272
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v281 int64
	_ = v281
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v289 int64
	_ = v289
	var v291 int64
	_ = v291
	var v296 int64
	_ = v296
	var v300 int64
	_ = v300
	var v304 int64
	_ = v304
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v309 int64
	_ = v309
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v431 int64
	_ = v431
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v22 + int32(16)
	return v431
L2:
	;
	v431 = int64(0)
	goto L1
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 10364, 4)))
	if v42 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 564, 4)))
	if v26&int32(8) == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v31
	F_my_error(m, int32(4090), int32(0), v22)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L6
L8:
	;
	return int64(0)
L9:
	;
	goto L2
L10:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
	goto L2
L11:
	;
	goto L12
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 752, 4)))
	v51 = F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m, v48, l0+int32(136))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
	if v51 != v53 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v55 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v55)
	goto L2
L15:
	;
	goto L16
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 752, 4)))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v60)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 752, 4)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v66 = m.G0
	v68 = v66 - int32(16)
	m.G0 = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 96, 8)))
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v75 = v63 + int32(168)
	v78 = F___pthread_rwlock_trywrlock(m, v75)
	mBase = m.M
	if v78 != int32(10) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v145 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1248, 1))) = uint8(v145)
	if v65 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L18:
	;
	goto L17
L19:
	;
	v83 = int32(-100)
	goto L20
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v85 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v98 = F___pthread_rwlock_trywrlock(m, v75)
	mBase = m.M
	if v98 != int32(10) {
		goto L18
	} else {
		goto L28
	}
L22:
	;
	goto L21
L23:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v88 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v89 = base.AtomicFence(m)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v90 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v93 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v94 = base.AtomicFence(m)
	v96 = v83 + int32(2)
	if v96 != 0 {
		v83 = v96
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	goto L29
L29:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v104 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L18
L31:
	;
	v138 = F___pthread_rwlock_trywrlock(m, v75)
	mBase = m.M
	if v138 == int32(10) {
		goto L29
	} else {
		goto L41
	}
L32:
	;
	goto L33
L33:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v114 = base.AtomicRmwCmpxchg32(m, v75, int32(4), v110, v110+int32(1))
	if v110 != v114 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v117 = v104 | int32(-2147483648)
	v119 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v104, v117)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v121 = F___timedwait(m, v75, v117)
	mBase = m.M
	goto L36
L35:
	;
	goto L34
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v129 = base.AtomicRmwCmpxchg32(m, v75, int32(4), v125, v125-int32(1))
	if v125 != v129 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v121 == int32(0) {
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	if v121 != int32(27) {
		goto L18
	} else {
		goto L40
	}
L40:
	;
	goto L31
L41:
	;
	goto L30
L42:
	;
	v200 = int32(-1)
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 96, 8)))
	if base.Ui64(v64) < base.Ui64(v201) {
		v356 = v200
		goto L81
	} else {
		goto L82
	}
L43:
	;
	v197 = v51
	goto L42
L44:
	;
	goto L45
L45:
	;
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 8)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 1))))
	if v150 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if int64(0) < v149 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	if int64(0) < v149 {
		goto L65
	} else {
		goto L66
	}
L49:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if base.Ui64(v155-v149) < base.Ui64(v51) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
	v166 = v164 - int64(1)
	v167 = v51 + v149
	if base.Ui64(v51) < base.Ui64(v164-v149) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v197 = v155 + int64(1)
	goto L42
L53:
	;
	v158 = v51 + v149
	if base.Ui64(v155) < base.Ui64(v158) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui64(v51) <= base.Ui64(v155) {
		v197 = v158
		goto L42
	} else {
		goto L55
	}
L55:
	;
	goto L52
L56:
	;
	v170 = v166
	goto L58
L57:
	;
	v170 = v167
	goto L58
L58:
	;
	if base.Ui64(v167) < base.Ui64(v164) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v172 = v166
	goto L61
L60:
	;
	v172 = v170
	goto L61
L61:
	;
	if base.Ui64(v51) < base.Ui64(v164) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v174 = v166
	goto L64
L63:
	;
	v174 = v172
	goto L64
L64:
	;
	v197 = v174
	goto L42
L65:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if v177-v149 < v51 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
	v188 = v186 - int64(1)
	v189 = v51 + v149
	if v51 < v186-v149 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v197 = v177 + int64(1)
	goto L42
L69:
	;
	v180 = v51 + v149
	if v177 < v180 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	if v51 <= v177 {
		v197 = v180
		goto L42
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	v192 = v188
	goto L74
L73:
	;
	v192 = v189
	goto L74
L74:
	;
	if v189 < v186 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v194 = v188
	goto L77
L76:
	;
	v194 = v192
	goto L77
L77:
	;
	if v51 < v186 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v196 = v188
	goto L80
L79:
	;
	v196 = v194
	goto L80
L80:
	;
	v197 = v196
	goto L42
L81:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v362 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 1248, 1))) = uint8(v362)
	goto L140
L82:
	;
	v203 = base.B2i32(v201 != v64)
	if v203 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v356 = int32(1)
	goto L81
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8))) = v197
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 96, 8))) = v64
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 8))) = v250
	if v250 != int64(0) {
		goto L108
	} else {
		goto L109
	}
L85:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 1))))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8)))
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 8)))
	if v208 <= int64(0) {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 128, 1))))
	if v235 != 0 {
		goto L84
	} else {
		goto L105
	}
L88:
	;
	if base.Ui64(v197) <= base.Ui64(v207) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	if base.Ui64(v207) <= base.Ui64(v197) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	if v206&int32(1) != 0 {
		v356 = v200
		goto L81
	} else {
		goto L91
	}
L91:
	;
	goto L88
L92:
	;
	if v208 <= int64(0) {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	if int64(0) < v208 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	if v206&int32(1) != 0 {
		v356 = v200
		goto L81
	} else {
		goto L95
	}
L95:
	;
	goto L92
L96:
	;
	if int64(0) < v208 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	if v207 <= v197 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	if v206&int32(1) == int32(0) {
		v356 = v200
		goto L81
	} else {
		goto L99
	}
L99:
	;
	goto L96
L100:
	;
	if v207 != v197 {
		goto L84
	} else {
		goto L104
	}
L101:
	;
	if v197 <= v207 {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	if v206&int32(1) == int32(0) {
		v356 = v200
		goto L81
	} else {
		goto L103
	}
L103:
	;
	goto L100
L104:
	;
	v356 = int32(0)
	goto L81
L105:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 344, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v237
	F_my_error(m, int32(4084), int32(0), v68)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L8
	} else {
		goto L106
	}
L106:
	;
	goto L83
L107:
	;
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v311 = base.B2i32(v307 <= int64(0))
	if v307 <= int64(0) {
		goto L126
	} else {
		goto L127
	}
L108:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 1))))
	v304 = v197
	v306 = v254
	v307 = v250
	goto L107
L109:
	;
	goto L110
L110:
	;
	v256 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 8))) = v256
	if v256 != int64(1) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401000, 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4)))
	v265 = base.I32_rem_u_s(v262, v264)
	v267 = base.I64_extend_i32_u(v265)
	goto L113
L112:
	;
	v267 = int64(0)
	goto L113
L113:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 1))))
	if v268 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8))) = v300
	v304 = v300
	v306 = v268
	v307 = v256
	goto L107
L115:
	;
	v300 = v296 + int64(1)
	goto L114
L116:
	;
	v272 = base.I64_rem_s(v197, v256)
	v278 = base.I64_rem_s(v267+v256-(v272+v272>>(uint(int64(63))%64)&v256), v256)
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if v279 < v197 {
		v296 = v279
		goto L115
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v286 = base.I64_rem_u_s(v197, v256)
	v288 = base.I64_rem_s(v267+v256-v286, v256)
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8)))
	if base.Ui64(v289) < base.Ui64(v197) {
		v296 = v289
		goto L115
	} else {
		goto L122
	}
L119:
	;
	v281 = v197 + v278
	if v279 < v281 {
		v296 = v279
		goto L115
	} else {
		goto L120
	}
L120:
	;
	if v279-v278 < v197 {
		v296 = v279
		goto L115
	} else {
		goto L121
	}
L121:
	;
	v300 = v281
	goto L114
L122:
	;
	v291 = v197 + v288
	if base.Ui64(v289) < base.Ui64(v291) {
		v296 = v289
		goto L115
	} else {
		goto L123
	}
L123:
	;
	if base.Ui64(v197) <= base.Ui64(v289-v288) {
		v300 = v291
		goto L114
	} else {
		goto L124
	}
L124:
	;
	v296 = v289
	goto L115
L125:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v304
	v332 = int32(0)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2324, 4)))
	v336 = F__ZN19sequence_definition5writeEP5TABLEb(m, v63, v57, base.B2i32(v333 != v332))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L8
	} else {
		goto L137
	}
L126:
	;
	if base.B2i32(base.Ui64(v304) < base.Ui64(v309))&v311&v306 != 0 {
		goto L125
	} else {
		goto L130
	}
L127:
	;
	if base.Ui64(v304) <= base.Ui64(v309) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	if v306&int32(1) != 0 {
		goto L125
	} else {
		goto L129
	}
L129:
	;
	goto L126
L130:
	;
	v319 = v306 ^ int32(1)
	v321 = base.B2i32(v307 <= int64(0))
	if v307 <= int64(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	if v201 != v64 {
		goto L125
	} else {
		goto L135
	}
L132:
	;
	if v304 <= v309 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	if v319&int32(1) != 0 {
		goto L125
	} else {
		goto L134
	}
L134:
	;
	goto L131
L135:
	;
	if v319&v321&base.B2i32(v304 < v309) != 0 {
		goto L125
	} else {
		goto L136
	}
L136:
	;
	v356 = int32(0)
	goto L81
L137:
	;
	if v336 == int32(0) {
		v356 = v332
		goto L81
	} else {
		goto L138
	}
L138:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 96, 8))) = v71
	goto L83
L139:
	;
	m.G0 = v68 + int32(16)
	if v356 == int32(0) {
		v431 = v51
		goto L1
	} else {
		goto L152
	}
L140:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v375 = int32(1)
	v379 = v374 & int32(2147483647)
	if v379 != v375 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v386 != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	v382 = v374 - v375
	goto L144
L143:
	;
	v382 = int32(0)
	goto L144
L144:
	;
	if v379 != int32(2147483647) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v386 = v382
	goto L147
L146:
	;
	v386 = int32(0)
	goto L147
L147:
	;
	v388 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v374, v386)
	if v388 != v374 {
		goto L140
	} else {
		goto L148
	}
L148:
	;
	goto L141
L149:
	;
	goto L139
L150:
	;
	v390 = int32(0)
	if base.B2i32(v373 == v390)&base.B2i32(v390 <= v374) != 0 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	F___wasilibc_futex_wake_wasix(m, v75, v379)
	mBase = m.M
	goto L149
L152:
	;
	v401 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v401)
	goto L2
}
func F__ZN16Item_func_signed5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v6 = F__ZN6String6appendEPKcm(m, l1, int32(8895441), int32(5))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 296, 4)))
		m.T0[v11].(func(*base.Module, int32, int32, int32))(m, v9, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v16 = F__ZN6String6appendEPKcm(m, l1, int32(8880522), int32(11))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN16Item_func_trt_id7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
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
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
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
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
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
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v251, v251__h uint64
	_, _ = v251, v251__h
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int64
	_ = v384
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v409 int64
	_ = v409
	var v441 int64
	_ = v441
	var v443 int64
	_ = v443
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int64
	_ = v483
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v508 int64
	_ = v508
	var v540 int64
	_ = v540
	var v542 int64
	_ = v542
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v557, v557__h uint64
	_, _ = v557, v557__h
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v586 int64
	_ = v586
	var v588 int32
	_ = v588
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
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v621 int32
	_ = v621
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v677 int64
	_ = v677
	var v678 int64
	_ = v678
	var v679 int64
	_ = v679
	var v680 int64
	_ = v680
	var v681 int64
	_ = v681
	var v682 int64
	_ = v682
	var v683 int64
	_ = v683
	var v693 int64
	_ = v693
	var v701 int64
	_ = v701
	var v703 int32
	_ = v703
	var v704 int64
	_ = v704
	var v706 int64
	_ = v706
	var v707 int64
	_ = v707
	var v708 int64
	_ = v708
	var v709 int64
	_ = v709
	var v710 int64
	_ = v710
	var v711 int64
	_ = v711
	var v712 int64
	_ = v712
	var v722 int64
	_ = v722
	var v730 int64
	_ = v730
	var v732 int32
	_ = v732
	var v733 int64
	_ = v733
	var v736 int32
	_ = v736
	var v744 int32
	_ = v744
	var v747, v747__h uint64
	_, _ = v747, v747__h
	var v751, v751__h uint64
	_, _ = v751, v751__h
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v786 int32
	_ = v786
	var v801 int32
	_ = v801
	var v802 int64
	_ = v802
	var v814 int32
	_ = v814
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v846 int32
	_ = v846
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v890 int32
	_ = v890
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int64
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v929 int32
	_ = v929
	var v930 int64
	_ = v930
	var v934 int32
	_ = v934
	var v937 int64
	_ = v937
	var v939 int32
	_ = v939
	var v941 int64
	_ = v941
	var v943 int32
	_ = v943
	var v952 int64
	_ = v952
	v9 = int64(0)
	v20 = m.G0
	v22 = v20 - int32(1360)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 348, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v22 + int32(1360)
	return v952
L2:
	;
	F__ZN8TR_tableD2Ev(m, v56)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L3
	} else {
		goto L217
	}
L3:
	;
	return int64(0)
L4:
	;
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v32) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v88 = m.G1
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(372))), 0, 4)))
	goto L29
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 132, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int64)(m, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L13
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v36 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
	v952 = v9
	goto L1
L12:
	;
	goto L11
L13:
	;
	v44 = m.G1
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(372))), 0, 4)))
	goto L14
L14:
	;
	if v42 == int64(-1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v50)
	v952 = int64(0)
	goto L1
L16:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	goto L21
L20:
	;
	v81 = int32(m.ExcTag)
	v82 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN8TR_tableD2Ev(m, v80)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L3
	} else {
		goto L28
	}
L21:
	;
	v56 = F__ZN8TR_tableC2EP3THDb(m, v22+int32(48), v47, int32(0))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v58 = F__ZN8TR_table5queryEy(m, v56, v42)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		v80 = v56
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v80 = int32(0)
	goto L20
L24:
	;
	goto L22
L25:
	;
	v61 = v58 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
	if v58 == int32(0) {
		v941 = int64(0)
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 116, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v68<<(uint(int32(2))%32))), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 116, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32) int64)(m, v72)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		v80 = v56
		goto L20
	} else {
		goto L27
	}
L27:
	;
	v941 = v75
	goto L2
L28:
	;
	{
		m.ExcTag = uint32(v81)
		m.ExcVals[0] = uint64(v82)
		m.ExcPending = 1
	}
	goto L3
L29:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1884, 1))))
	if v94&int32(4) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 332, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32) int32)(m, v99, v91, v22+int32(12), v97)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L34
	}
L31:
	;
	v97 = int32(64)
	goto L33
L32:
	;
	v97 = int32(32)
	goto L33
L33:
	;
	goto L30
L34:
	;
	if v104 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v106 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v106)
	v952 = v9
	goto L1
L36:
	;
	goto L37
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v108) <= base.Ui32(int32(1)) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L44
L39:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	v120 = v111
	goto L38
L40:
	;
	goto L41
L41:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 172, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v116)
	v120 = v116
	goto L38
L43:
	;
	F__ZN8TR_tableD2Ev(m, v128)
	mBase = m.M
	v939 = m.ExcPending
	if v939 != 0 {
		goto L3
	} else {
		goto L216
	}
L44:
	;
	goto L47
L45:
	;
	v937 = v908
	goto L43
L46:
	;
	v929 = int32(m.ExcTag)
	v930 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN8TR_tableD2Ev(m, v913)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L3
	} else {
		goto L215
	}
L47:
	;
	v123 = m.G1
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(372))), 0, 4)))
	goto L50
L48:
	;
	v131 = v22 + int32(12)
	v133 = v120 & int32(1)
	v134 = int32(0)
	v135 = m.G0
	v137 = v135 - int32(224)
	m.G0 = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	if v139 != 0 {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v913 = v99
	goto L46
L50:
	;
	v128 = F__ZN8TR_tableC2EP3THDb(m, v22+int32(48), v126, int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	m.G0 = v137 + int32(224)
	v890 = v871 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v890)
	if v871 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L53:
	;
	v177 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 184, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 128, 4))) = v177
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 140, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 168, 8)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 48, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 132, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 4))) = v128
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 52, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 112, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 120, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 116, 4))) = v137 + int32(112)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 76, 1))))
	goto L69
L54:
	;
	v141 = F__Znwm(m, int32(48))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1308, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4))) = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 212, 4)))
	v148 = F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m, v146, v128, v141)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L56
	}
L56:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 212, 4))) = v147
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4)))
	if v153 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v157 = int32(0)
	v161 = F__ZN8TR_table5checkEb(m, v128, base.B2i32(v148 == v157))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if v148 != 0 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	if v161 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v163 = v157
	goto L63
L62:
	;
	v163 = int32(2)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v163
	if v161 == int32(0) {
		goto L53
	} else {
		goto L64
	}
L64:
	;
	v871 = v134
	goto L52
L65:
	;
	v170 = int32(2)
	goto L67
L66:
	;
	v170 = int32(0)
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v170
	if v148 == int32(0) {
		v871 = v134
		goto L52
	} else {
		goto L68
	}
L68:
	;
	goto L53
L69:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
	v202 = F_alloc_root(m, v200, int32(176))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L76
L71:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 140, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 76, 1))) = uint8(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 52, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 4))) = v187
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 168, 8))) = v183
	goto L204
L75:
	;
	v825 = int32(0)
	v828 = v825
	v846 = v825
	goto L74
L76:
	;
	if v202 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v801 = int32(m.ExcTag)
	v802 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 140, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 76, 1))) = uint8(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 52, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 4))) = v187
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 168, 8))) = v183
	goto L195
L79:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 116, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
	v216 = F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m, v202, v210, v186+int32(44), v215)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		v786 = v134
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	base.Simd_p_fx982(m, v131, v137)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 4)))
	goto L83
L82:
	;
	goto L81
L83:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4)))
	v230 = F_alloc_root(m, v228, int32(120))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v230 != 0 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		v786 = v134
		goto L78
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v239 = F__ZN4ItemC2EP3THD(m, v230, v238)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 12, 4))) = int32(18519836)
	v244 = int32(6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 2))) = uint16(v244)
	base.Simd_p_fx983(m, v137, v239)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 116, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 80, 4))) = int32(16288620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(16287744)
	goto L91
L89:
	;
	goto L90
L90:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 20, 4)))
	if v133 != 0 {
		goto L125
	} else {
		goto L126
	}
L91:
	;
	v262 = v239 + int32(84)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 84, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
	if v263|v264 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 68, 2))))
	v349 = v344&int32(65534) | base.B2i32(v339 != int32(0))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 68, 2))) = uint16(v349)
	goto L90
L94:
	;
	v270 = int32(1)
	goto L96
L95:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 92, 4)))
	v270 = base.B2i32(v267 != int32(0))
	goto L96
L96:
	;
	v273 = v137 + int32(40)
	v274 = int32(0)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 32, 4)))
	if v277 == int32(2) {
		v339 = v274
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L92
L98:
	;
	goto L97
L99:
	;
	if v270 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v331
	v339 = int32(1)
	goto L98
L101:
	;
	goto L104
L102:
	;
	goto L103
L103:
	;
	goto L122
L104:
	;
	v284 = int32(2)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	if v285 == int32(0) {
		v331 = v284
		goto L100
	} else {
		goto L107
	}
L106:
	;
	v292 = int32(2)
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 28, 1))))
	if v293 != 0 {
		v331 = v292
		goto L100
	} else {
		goto L109
	}
L107:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	if v288 == int32(0) {
		v331 = v284
		goto L100
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	goto L110
L110:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	if v298 == int32(0) {
		v339 = v274
		goto L98
	} else {
		goto L111
	}
L111:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(18548351))), 0, 1))))
	if base.Ui32(v301) <= base.Ui32(v304) {
		v339 = v274
		goto L98
	} else {
		goto L112
	}
L112:
	;
	if v298 != int32(2) {
		v331 = v292
		goto L100
	} else {
		goto L113
	}
L113:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	if v308&int32(3) != 0 {
		v331 = v292
		goto L100
	} else {
		goto L114
	}
L114:
	;
	v312 = base.I32_rem_u_s(v308, int32(100))
	if v312 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v316 = base.I32_rem_u_s(v308, int32(400))
	if v301 != int32(29) {
		v331 = v292
		goto L100
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	if v301 != int32(29) {
		v331 = v292
		goto L100
	} else {
		goto L121
	}
L118:
	;
	if v308 == int32(0) {
		v331 = v292
		goto L100
	} else {
		goto L119
	}
L119:
	;
	if v316 != 0 {
		v331 = v292
		goto L100
	} else {
		goto L120
	}
L120:
	;
	v339 = v274
	goto L98
L121:
	;
	v339 = v274
	goto L98
L122:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v331 = v327 | int32(8)
	goto L100
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 76, 4))) = v571
	v577 = int32(0)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v582 = F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m, v578, v128, v137+int32(76), v577)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		v786 = v577
		goto L78
	} else {
		goto L150
	}
L124:
	;
	if v356 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L125:
	;
	goto L128
L126:
	;
	goto L127
L127:
	;
	goto L133
L128:
	;
	v356 = F_alloc_root(m, v354, int32(440))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		v786 = v134
		goto L78
	} else {
		goto L132
	}
L131:
	;
	goto L124
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	v365 = F_alloc_root(m, v354, int32(440))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v365 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		v786 = v134
		goto L78
	} else {
		goto L137
	}
L136:
	;
	goto L134
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	v571 = int32(0)
	goto L123
L139:
	;
	goto L140
L140:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v377 = F__ZN4ItemC2EP3THD(m, v365, v376)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 96, 4))) = int32(2)
	v380 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 80, 4))) = v380
	v382 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 112, 1))) = uint8(v382)
	v384 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 104, 8))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 92, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 88, 4))) = v202
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 120, 8))) = v384
	v391 = v377 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 84, 4))) = v391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = int32(16360184)
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 68, 2))))
	v397 = v395 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 68, 2))) = uint16(v397)
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 70, 2))))
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = int32(16361128)
	v407 = v400 | v399
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 70, 2))) = uint16(v407)
	v409 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 200, 8))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 192, 4))) = v377 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 184, 8))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 168, 4))) = v380
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 164, 1))) = uint8(v382)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 140, 4))) = v377 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 136, 4))) = v391
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 208, 2))) = uint16(v380)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 300, 8))) = v409
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 309, 1))) = uint8(v380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 292, 4))) = v377 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 196, 4))) = v380
	v441 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v443 = v441 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))) != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v448 = int32(-1)
	goto L143
L142:
	;
	v448 = base.I32_wrap_i64(v443)
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4))) = v448
	v450 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 308, 1))) = uint8(v450)
	v452 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 392, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 296, 4))) = v450
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 412, 2))) = uint16(v450)
	v458, v458__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v377, int32(396), v458, v458__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 416, 4))) = v452
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 436, 2))) = uint16(v450)
	base.Simd_p_v128_store(m, v377, int32(420), v458, v458__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 128, 4))) = int32(16232184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = int32(16231272)
	v571 = v377
	goto L123
L144:
	;
	v571 = int32(0)
	goto L123
L145:
	;
	goto L146
L146:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v476 = F__ZN4ItemC2EP3THD(m, v356, v475)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 96, 4))) = int32(2)
	v479 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 80, 4))) = v479
	v481 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 112, 1))) = uint8(v481)
	v483 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 104, 8))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 92, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 88, 4))) = v202
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 120, 8))) = v483
	v490 = v476 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 84, 4))) = v490
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = int32(16360184)
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 68, 2))))
	v496 = v494 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 68, 2))) = uint16(v496)
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 70, 2))))
	v499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = int32(16361128)
	v506 = v499 | v498
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 70, 2))) = uint16(v506)
	v508 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 200, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 192, 4))) = v476 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 184, 8))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 168, 4))) = v479
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 164, 1))) = uint8(v481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 140, 4))) = v476 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 136, 4))) = v490
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 208, 2))) = uint16(v479)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 300, 8))) = v508
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 309, 1))) = uint8(v479)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 292, 4))) = v476 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 196, 4))) = v479
	v540 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v542 = v540 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v542)>>(uint(int64(32))%64))) != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v547 = int32(-1)
	goto L149
L148:
	;
	v547 = base.I32_wrap_i64(v542)
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 4))) = v547
	v549 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 308, 1))) = uint8(v549)
	v551 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 392, 4))) = v551
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 296, 4))) = v549
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 412, 2))) = uint16(v549)
	v557, v557__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v476, int32(396), v557, v557__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 416, 4))) = v551
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 436, 2))) = uint16(v549)
	base.Simd_p_v128_store(m, v476, int32(420), v557, v557__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 128, 4))) = int32(16230264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = int32(16229352)
	v571 = v476
	goto L123
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 124, 4))) = v582
	if v582 != 0 {
		goto L75
	} else {
		goto L151
	}
L151:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v586 = int64(0)
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 76, 4)))
	v592 = F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m, v585, v586, v586, v588, int32(0), v137+int32(124))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		v786 = v577
		goto L78
	} else {
		goto L152
	}
L152:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 124, 4)))
	if v595 != 0 {
		v828 = v592
		v846 = int32(0)
		goto L74
	} else {
		goto L153
	}
L153:
	;
	if v592 == int32(0) {
		goto L75
	} else {
		goto L154
	}
L154:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v602 = int32(0)
	v603 = int32(1)
	v606 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v137+int32(128), v600, v601, v592, v602, v603, v603, v602)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		v786 = v592
		goto L78
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 124, 4))) = v606
	v621 = int32(0)
	goto L157
L156:
	;
	v770 = int32(0)
	if v621&int32(1) == v770 {
		v828 = v592
		v846 = v770
		goto L74
	} else {
		goto L191
	}
L157:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 136, 4)))
	v632 = m.T0[v631].(func(*base.Module, int32) int32)(m, v137+int32(128))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		v786 = v592
		goto L78
	} else {
		goto L159
	}
L158:
	;
	v828 = v592
	v846 = int32(0)
	goto L74
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 124, 4))) = v632
	if v632 != 0 {
		goto L156
	} else {
		goto L160
	}
L160:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1304, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 10404, 4)))
	if v636 != 0 {
		goto L156
	} else {
		goto L161
	}
L161:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16248, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 556, 4)))
	if v638 == int32(5) {
		goto L156
	} else {
		goto L162
	}
L162:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 4)))
	if v641 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	if v649 != int32(5) {
		goto L157
	} else {
		goto L190
	}
L164:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 172, 4)))
	v644 = m.T0[v643].(func(*base.Module, int32) int32)(m, v641)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		v786 = v592
		goto L78
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 116, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 12, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 428, 4)))
	v662 = m.T0[v661].(func(*base.Module, int32, int32, int32) int32)(m, v656, v137+int32(4), int32(0))
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		v786 = v592
		goto L78
	} else {
		goto L169
	}
L167:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 16248, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 556, 4)))
	if v644^int32(1)|base.B2i32(v649 == int32(5)) != 0 {
		goto L163
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	if v662 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	if v621&int32(1) == int32(0) {
		goto L174
	} else {
		goto L175
	}
L171:
	;
	goto L172
L172:
	;
	v828 = v592
	v846 = int32(0)
	goto L74
L173:
	;
	v621 = int32(1)
	goto L157
L174:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 72, 4))) = v744
	base.Simd_p_fx984(m, v137)
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 424, 4)))
	if v756 == int32(0) {
		goto L173
	} else {
		goto L189
	}
L175:
	;
	v671 = v137 + int32(4)
	v673 = v137 + int32(40)
	v677 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 24, 4))))
	v678 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 20, 4))))
	v679 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 16, 4))))
	v680 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 12, 4))))
	v681 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 8, 4))))
	v682 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 4, 4))))
	v683 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4))))
	v693 = int64(60)
	v701 = v677 + (v678+(v679+(v680+(v681+(v682+v683*int64(13))<<(uint(int64(5))%64))*int64(24))*v693)*v693)*int64(1000000)
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 28, 1))))
	if v703 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v736 == int32(0) {
		goto L173
	} else {
		goto L183
	}
L177:
	;
	v704 = int64(0) - v701
	goto L179
L178:
	;
	v704 = v701
	goto L179
L179:
	;
	v706 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 24, 4))))
	v707 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 20, 4))))
	v708 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 16, 4))))
	v709 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 12, 4))))
	v710 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 8, 4))))
	v711 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 4, 4))))
	v712 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))))
	v722 = int64(60)
	v730 = v706 + (v707+(v708+(v709+(v710+(v711+v712*int64(13))<<(uint(int64(5))%64))*int64(24))*v722)*v722)*int64(1000000)
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 1))))
	if v732 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v733 = int64(0) - v730
	goto L182
L181:
	;
	v733 = v730
	goto L182
L182:
	;
	v736 = base.B2i32(base.Ui64(v733) < base.Ui64(v704)) - base.B2i32(base.Ui64(v704) < base.Ui64(v733))
	goto L176
L183:
	;
	if v133 != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	if v736 < int32(0) {
		goto L174
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	if v736 <= int32(0) {
		goto L173
	} else {
		goto L188
	}
L187:
	;
	goto L173
L188:
	;
	goto L174
L189:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 40, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 36, 4)))
	base.MemoryCopy(m, v759, v760, v756)
	goto L173
L190:
	;
	goto L158
L191:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 424, 4)))
	if v777 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 36, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 40, 4)))
	base.MemoryCopy(m, v778, v779, v777)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v828 = v592
	v846 = int32(1)
	goto L74
L195:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v137+int32(128))
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v786 != 0 {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L199
	}
L198:
	;
	goto L196
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L200:
	;
	F__ZN10SQL_SELECTD2Ev(m, v786)
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	{
		m.ExcTag = uint32(v801)
		m.ExcVals[0] = uint64(v802)
		m.ExcPending = 1
	}
	v913 = v128
	goto L46
L203:
	;
	goto L202
L204:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v137+int32(128))
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v828 == int32(0) {
		v871 = v846
		goto L52
	} else {
		goto L209
	}
L206:
	;
	m.ExcPending = 0
	m.G0 = v137
	F__ZSt9terminatev(m)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L208
	}
L207:
	;
	goto L205
L208:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L209:
	;
	F__ZN10SQL_SELECTD2Ev(m, v828)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L210
	}
L210:
	;
	v871 = v846
	goto L52
L211:
	;
	v937 = int64(0) - base.I64_extend_i32_u(v120)&int64(1)
	goto L43
L212:
	;
	goto L213
L213:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 116, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900+v901<<(uint(int32(2))%32))), 0, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 116, 4)))
	v908 = m.T0[v907].(func(*base.Module, int32) int64)(m, v905)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		v913 = v128
		goto L46
	} else {
		goto L214
	}
L214:
	;
	goto L45
L215:
	;
	{
		m.ExcTag = uint32(v929)
		m.ExcVals[0] = uint64(v930)
		m.ExcPending = 1
	}
	goto L3
L216:
	;
	v952 = v937
	goto L1
L217:
	;
	v952 = v941
	goto L1
}
func F__ZN16Item_proc_string8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 float64
	_ = v18
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v9, v10, v11, v7+int32(8), v7+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return float64(0)
	} else {
		m.G0 = v7 + int32(16)
		return v18
	}
}
func F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v8)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v10)
	v12 = int32(68)
	v13, v13__h = base.Simd_p_v128_load32_zero(m, l0, v12)
	__sv1, __sv1__h = base.Simd_p_v128_or(v13, v13__h, 0x10004, 0x0)
	base.Simd_p_v128_store32_lane(m, l0, v12, v4, __sv1, __sv1__h)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v21)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
				v31 = v29 | int32(128)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v31)
			} else {
			}
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2320, 4)))
			if v34 == int32(0) {
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1408, 4)))
				if v38 == int32(0) {
				} else {
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
					v43 = v41 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))) = uint16(v43)
				}
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v46
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
			if v52&int32(4096) != 0 {
				v55 = int32(223)
			} else {
				v55 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v55
			return int32(0)
		}
	}
}
func F__ZN16Item_sp_variable7val_refEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 672, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4)))
		m.T0[v9].(func(*base.Module, int32, int32, int32))(m, l0, v6, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN16Item_sum_min_max11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == v3 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v7, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			v17 = v10
			return v17
		}
	} else {
		v17 = v3
		return v17
	}
}
func F__ZN16Item_sum_min_max8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v7 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 332, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32) int32)(m, v10, l1, l2, l3)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
			v20 = v13
			return v20
		}
	} else {
		v20 = int32(1)
		return v20
	}
}
func F__ZN16Item_window_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v45 int32
	_ = v45
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v6 == int32(1) {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
		return int32(0)
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
		if v13 == int32(1) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			if v17 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
				v23 = v18 & v19
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 506, 1))))
				v23 = v22
			}
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v23 != v24))
			if v23 != 0 {
				v45 = v24
				return v45
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, l1)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					return v30
				}
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
			v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v36, l1)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
				v45 = v39
				return v45
			}
		}
	}
}
func F__ZN16Item_window_funcC2EP3THDP8Item_sumP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 124, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 116, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(17021164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))))
	v31 = v29 | int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v31)
	return v5
}
