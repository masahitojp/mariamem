package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sql_cmd_update13execute_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	v6 = m.G0
	F__ZN9Statement16push_active_stmtE15active_dml_stmt(m, l1, int32(2))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 688, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = int32(1)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
		if v16 == int32(0) {
			v19 = F__ZN14Sql_cmd_update19update_single_tableEP3THD(m, l0, l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				v68 = int32(m.ExcTag)
				v69 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v74 = F_pop_dynamic(m, l1+int32(124))
				mBase = m.M
				{
					m.ExcTag = uint32(v68)
					m.ExcVals[0] = uint64(v69)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v34 = v19
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 556, 4)))
				v39 = v34 | base.B2i32(v36 == int32(5))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
				if v40 != int32(1) {
					v86 = v39
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v87 == int32(0) {
						v110 = v86
						v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
						v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
						v118 = F_pop_dynamic(m, l1+int32(124))
						mBase = m.M
						return v110
					} else {
						if v86 == int32(0) {
							v102 = v87
						} else {
							v93 = v87
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
							if v94 != int32(1) {
								v102 = v93
							} else {
								v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
								v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
								v102 = v93
							}
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
						m.T0[v104].(func(*base.Module, int32))(m, v102)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v110 = int32(0)
							v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
							v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
							v118 = F_pop_dynamic(m, l1+int32(124))
							mBase = m.M
							return v110
						}
					}
				} else {
					if v39 != 0 {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
						m.T0[v45].(func(*base.Module, int32))(m, v43)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							v68 = int32(m.ExcTag)
							v69 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							v74 = F_pop_dynamic(m, l1+int32(124))
							mBase = m.M
							{
								m.ExcTag = uint32(v68)
								m.ExcVals[0] = uint64(v69)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v48 != 0 {
								v93 = v48
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
								if v94 != int32(1) {
									v102 = v93
								} else {
									v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
									v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
									v102 = v93
								}
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
								m.T0[v104].(func(*base.Module, int32))(m, v102)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v110 = int32(0)
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								}
							} else {
								v110 = int32(1)
								v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
								v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
								v118 = F_pop_dynamic(m, l1+int32(124))
								mBase = m.M
								return v110
							}
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4160, 1))))
						if v51 == int32(0) {
							v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 1))))
							if v54&int32(8) == int32(0) {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v79 == int32(0) {
									v110 = int32(0)
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								} else {
									v102 = v79
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
									m.T0[v104].(func(*base.Module, int32))(m, v102)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v110 = int32(0)
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
									}
								}
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2352, 4)))
								v64 = F__ZN13Explain_query12send_explainEP3THDb(m, v59, l1, int32(base.Ui32(v51&int32(2))>>(uint(int32(1))%32)))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									v68 = int32(m.ExcTag)
									v69 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v6
									v74 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									{
										m.ExcTag = uint32(v68)
										m.ExcVals[0] = uint64(v69)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									v86 = base.B2i32(v64 != int32(0))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v87 == int32(0) {
										v110 = v86
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
									} else {
										if v86 == int32(0) {
											v102 = v87
										} else {
											v93 = v87
											v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
											if v94 != int32(1) {
												v102 = v93
											} else {
												v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
												v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
												v102 = v93
											}
										}
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
										m.T0[v104].(func(*base.Module, int32))(m, v102)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											v110 = int32(0)
											v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
											v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
											v118 = F_pop_dynamic(m, l1+int32(124))
											mBase = m.M
											return v110
										}
									}
								}
							}
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2352, 4)))
							v64 = F__ZN13Explain_query12send_explainEP3THDb(m, v59, l1, int32(base.Ui32(v51&int32(2))>>(uint(int32(1))%32)))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								v68 = int32(m.ExcTag)
								v69 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v6
								v74 = F_pop_dynamic(m, l1+int32(124))
								mBase = m.M
								{
									m.ExcTag = uint32(v68)
									m.ExcVals[0] = uint64(v69)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								v86 = base.B2i32(v64 != int32(0))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v87 == int32(0) {
									v110 = v86
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								} else {
									if v86 == int32(0) {
										v102 = v87
									} else {
										v93 = v87
										v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
										if v94 != int32(1) {
											v102 = v93
										} else {
											v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
											v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
											v102 = v93
										}
									}
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
									m.T0[v104].(func(*base.Module, int32))(m, v102)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v110 = int32(0)
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
									}
								}
							}
						}
					}
				}
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4059, 1))))
			if v22&int32(16) != 0 {
				v30 = int32(0)
			} else {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
				v30 = base.B2i32(v25&int32(96) != int32(0))
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v30)
			v32 = F__ZN11Sql_cmd_dml13execute_innerEP3THD(m, l0, l1)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v68 = int32(m.ExcTag)
				v69 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v74 = F_pop_dynamic(m, l1+int32(124))
				mBase = m.M
				{
					m.ExcTag = uint32(v68)
					m.ExcVals[0] = uint64(v69)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v34 = v32
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 556, 4)))
				v39 = v34 | base.B2i32(v36 == int32(5))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
				if v40 != int32(1) {
					v86 = v39
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v87 == int32(0) {
						v110 = v86
						v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
						v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
						v118 = F_pop_dynamic(m, l1+int32(124))
						mBase = m.M
						return v110
					} else {
						if v86 == int32(0) {
							v102 = v87
						} else {
							v93 = v87
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
							if v94 != int32(1) {
								v102 = v93
							} else {
								v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
								v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
								v102 = v93
							}
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
						m.T0[v104].(func(*base.Module, int32))(m, v102)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v110 = int32(0)
							v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
							v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
							v118 = F_pop_dynamic(m, l1+int32(124))
							mBase = m.M
							return v110
						}
					}
				} else {
					if v39 != 0 {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
						m.T0[v45].(func(*base.Module, int32))(m, v43)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							v68 = int32(m.ExcTag)
							v69 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							v74 = F_pop_dynamic(m, l1+int32(124))
							mBase = m.M
							{
								m.ExcTag = uint32(v68)
								m.ExcVals[0] = uint64(v69)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v48 != 0 {
								v93 = v48
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
								if v94 != int32(1) {
									v102 = v93
								} else {
									v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
									v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
									v102 = v93
								}
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
								m.T0[v104].(func(*base.Module, int32))(m, v102)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v110 = int32(0)
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								}
							} else {
								v110 = int32(1)
								v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
								v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
								v118 = F_pop_dynamic(m, l1+int32(124))
								mBase = m.M
								return v110
							}
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4160, 1))))
						if v51 == int32(0) {
							v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4058, 1))))
							if v54&int32(8) == int32(0) {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v79 == int32(0) {
									v110 = int32(0)
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								} else {
									v102 = v79
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
									m.T0[v104].(func(*base.Module, int32))(m, v102)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v110 = int32(0)
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
									}
								}
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2352, 4)))
								v64 = F__ZN13Explain_query12send_explainEP3THDb(m, v59, l1, int32(base.Ui32(v51&int32(2))>>(uint(int32(1))%32)))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									v68 = int32(m.ExcTag)
									v69 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v6
									v74 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									{
										m.ExcTag = uint32(v68)
										m.ExcVals[0] = uint64(v69)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									v86 = base.B2i32(v64 != int32(0))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v87 == int32(0) {
										v110 = v86
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
									} else {
										if v86 == int32(0) {
											v102 = v87
										} else {
											v93 = v87
											v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
											if v94 != int32(1) {
												v102 = v93
											} else {
												v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
												v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
												v102 = v93
											}
										}
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
										m.T0[v104].(func(*base.Module, int32))(m, v102)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											v110 = int32(0)
											v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
											v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
											v118 = F_pop_dynamic(m, l1+int32(124))
											mBase = m.M
											return v110
										}
									}
								}
							}
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2352, 4)))
							v64 = F__ZN13Explain_query12send_explainEP3THDb(m, v59, l1, int32(base.Ui32(v51&int32(2))>>(uint(int32(1))%32)))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								v68 = int32(m.ExcTag)
								v69 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v6
								v74 = F_pop_dynamic(m, l1+int32(124))
								mBase = m.M
								{
									m.ExcTag = uint32(v68)
									m.ExcVals[0] = uint64(v69)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								v86 = base.B2i32(v64 != int32(0))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v87 == int32(0) {
									v110 = v86
									v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
									v118 = F_pop_dynamic(m, l1+int32(124))
									mBase = m.M
									return v110
								} else {
									if v86 == int32(0) {
										v102 = v87
									} else {
										v93 = v87
										v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
										if v94 != int32(1) {
											v102 = v93
										} else {
											v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v97
											v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 80, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v99
											v102 = v93
										}
									}
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
									m.T0[v104].(func(*base.Module, int32))(m, v102)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v110 = int32(0)
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3808, 8))) = v112 + v113
										v118 = F_pop_dynamic(m, l1+int32(124))
										mBase = m.M
										return v110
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
