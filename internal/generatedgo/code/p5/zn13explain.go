package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Explain_query13print_explainEP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v7, l0, l1, l2, l3)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v16 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v16, l0, l1, l2, l3)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(int32(2)) <= base.Ui32(v23) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				if v27 != 0 {
					v38 = v27
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v38, l0, l1, l2, l3)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = v41
						return v43
					}
				} else {
					v29 = int32(1)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if base.Ui32(v30) < base.Ui32(int32(2)) {
						v43 = v29
						return v43
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						if v34 == int32(0) {
							v43 = v29
							return v43
						} else {
							v38 = v34
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
							v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v38, l0, l1, l2, l3)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v43 = v41
								return v43
							}
						}
					}
				}
			} else {
				v29 = int32(1)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				if base.Ui32(v30) < base.Ui32(int32(2)) {
					v43 = v29
					return v43
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
					if v34 == int32(0) {
						v43 = v29
						return v43
					} else {
						v38 = v34
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v38, l0, l1, l2, l3)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = v41
							return v43
						}
					}
				}
			}
		}
	}
}
func F__ZN13Explain_query16add_upd_del_planEP14Explain_update(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v6 + int64(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v18 = F_gettimeofday(m, v15)
	mBase = m.M
	if v18 == int32(0) {
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
		v30 = v21 + v22*int64(1000000)
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
		v30 = v27 + int64(1)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v30
	m.G0 = v15 + int32(16)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v30 - v35 + v37
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10640, 4)))
	if v41 != 0 {
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10648, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v42 + (v30 - v43)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10640, 4))) = int32(0)
	} else {
	}
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v49 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10648, 8))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10640, 4))) = v49
	} else {
	}
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v52 == int32(0) {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 10628, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 10628, 4))) = v56 + int32(1)
	} else {
	}
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v61)
	return
}
func F__ZN13Explain_query16query_plan_readyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v5 + int64(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = F_gettimeofday(m, v14)
	mBase = m.M
	if v17 == int32(0) {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
		v29 = v20 + v21*int64(1000000)
	} else {
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
		v29 = v26 + int64(1)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v29
	m.G0 = v14 + int32(16)
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v29 - v34 + v36
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10640, 4)))
	if v40 != 0 {
		v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8)))
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10648, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v41 + (v29 - v42)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10640, 4))) = int32(0)
	} else {
	}
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v48 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10648, 8))) = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10640, 4))) = v48
	} else {
	}
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v51 == int32(0) {
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10628, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10628, 4))) = v55 + int32(1)
	} else {
	}
	v60 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v60)
	return
}
func F__ZN13Explain_query8add_nodeEP12Explain_node(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v13 + int64(1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		if v19 == int32(0) {
			v24 = l0 + int32(12)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if base.Ui32(v27) < base.Ui32(v29) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v52 = v31
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v27<<(uint(int32(2))%32))), 0, 4)))
					if v58 == int32(0) {
						v67 = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
						m.T0[v62].(func(*base.Module, int32))(m, v58)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
							v67 = v65
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
					v34 = int32(1)
					v35 = v27 + v34
					v37 = v29 << (uint(v34) % 32)
					if base.Ui32(v37) < base.Ui32(v35) {
						v39 = v35
					} else {
						v39 = v37
					}
					v40 = F_allocate_dynamic(m, v24, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						if base.Ui32(v39) <= base.Ui32(v29) {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if base.Ui32(v50) <= base.Ui32(v27) {
								v67 = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v52 = v49
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v27<<(uint(int32(2))%32))), 0, 4)))
								if v58 == int32(0) {
									v67 = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								} else {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
									m.T0[v62].(func(*base.Module, int32))(m, v58)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
										v67 = v65
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
										m.G0 = v11 + int32(16)
										return
									}
								}
							}
						} else {
							if v40 != 0 {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if base.Ui32(v50) <= base.Ui32(v27) {
									v67 = v49
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								} else {
									v52 = v49
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v27<<(uint(int32(2))%32))), 0, 4)))
									if v58 == int32(0) {
										v67 = v52
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
										m.G0 = v11 + int32(16)
										return
									} else {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										m.T0[v62].(func(*base.Module, int32))(m, v58)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
											v67 = v65
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
											m.G0 = v11 + int32(16)
											return
										}
									}
								}
							} else {
								F_set_dynamic(m, v24, v11+int32(8), v39-int32(1))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									if base.Ui32(v50) <= base.Ui32(v27) {
										v67 = v49
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
										m.G0 = v11 + int32(16)
										return
									} else {
										v52 = v49
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v27<<(uint(int32(2))%32))), 0, 4)))
										if v58 == int32(0) {
											v67 = v52
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
											m.G0 = v11 + int32(16)
											return
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
											m.T0[v62].(func(*base.Module, int32))(m, v58)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return
											} else {
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
												v67 = v65
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v27<<(uint(int32(2))%32))), 0, 4))) = l1
												m.G0 = v11 + int32(16)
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
		} else {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			if v74 == int32(-1) {
				m.G0 = v11 + int32(16)
				return
			} else {
				v78 = l0 + int32(40)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				if base.Ui32(v74) < base.Ui32(v79) {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
					v103 = v81
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v74<<(uint(int32(2))%32))), 0, 4)))
					if v108 == int32(0) {
						v117 = v103
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
						m.T0[v112].(func(*base.Module, int32))(m, v108)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v117 = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
					v84 = int32(1)
					v85 = v79 << (uint(v84) % 32)
					v87 = v74 + v84
					if base.Ui32(v87) < base.Ui32(v85) {
						v89 = v85
					} else {
						v89 = v87
					}
					v90 = F_allocate_dynamic(m, v78, v89)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return
					} else {
						if v90 == int32(0) {
							F_set_dynamic(m, v78, v11+int32(12), v89-int32(1))
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
								if base.Ui32(v101) <= base.Ui32(v74) {
									v117 = v100
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								} else {
									v103 = v100
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v74<<(uint(int32(2))%32))), 0, 4)))
									if v108 == int32(0) {
										v117 = v103
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
										m.G0 = v11 + int32(16)
										return
									} else {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
										m.T0[v112].(func(*base.Module, int32))(m, v108)
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return
										} else {
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
											v117 = v115
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
											m.G0 = v11 + int32(16)
											return
										}
									}
								}
							}
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							if base.Ui32(v101) <= base.Ui32(v74) {
								v117 = v100
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v103 = v100
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v74<<(uint(int32(2))%32))), 0, 4)))
								if v108 == int32(0) {
									v117 = v103
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
									m.T0[v112].(func(*base.Module, int32))(m, v108)
									mBase = m.M
									v114 = m.ExcPending
									if v114 != 0 {
										return
									} else {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
										v117 = v115
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v74<<(uint(int32(2))%32))), 0, 4))) = l1
										m.G0 = v11 + int32(16)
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
func F__ZN13Explain_query8get_nodeEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(l1) < base.Ui32(v4) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+l1<<(uint(int32(2))%32))), 0, 4)))
		if v10 != 0 {
			v20 = v10
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			if base.Ui32(v13) <= base.Ui32(l1) {
				v20 = int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+l1<<(uint(int32(2))%32))), 0, 4)))
				v20 = v19
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if base.Ui32(v13) <= base.Ui32(l1) {
			v20 = int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+l1<<(uint(int32(2))%32))), 0, 4)))
			v20 = v19
		}
	}
	return v20
}
