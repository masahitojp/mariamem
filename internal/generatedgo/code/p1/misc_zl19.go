package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v16 == v5 {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
		if v19 == int32(1) {
			v22 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v22)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			F_my_free(m, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v29
				v123 = v29
				v126 = v5
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
				m.G0 = v14 + int32(16)
				return v126
			}
		} else {
			v29 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v29
			v123 = v29
			v126 = v5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
			m.G0 = v14 + int32(16)
			return v126
		}
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		v34 = v16 + v33
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
		v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, v32, v16, v34)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = base.B2i32(base.Ui32(l1) < base.Ui32(v37))
			if v39 == int32(0) {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v49 = v42
				v50 = v37
				v51 = int32(18485424)
				v53 = v14 + int32(12)
				v54 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v54
				if v32 == v51 {
					v79 = v54
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(16))), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485440, 0, 4)))
					if v64 == v67 {
						v79 = v54
					} else {
						if v32 == int32(18521900) {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485424, 84, 4)))
							v72 = base.I32_rem_u_s(v49, v71)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v72
							if v72 == int32(0) {
								v79 = v54
							} else {
								v79 = int32(1)
							}
						} else {
							v79 = int32(1)
						}
					}
				}
				if v79 != 0 {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485512, 0, 4)))
					v82 = v81 * v50
					v85 = F_alloc_root(m, l0, v82+int32(1))
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						if v85 == int32(0) {
							v111 = int32(0)
							v112 = v82
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
									v123 = v112
									v126 = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
									m.G0 = v14 + int32(16)
									return v126
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
								v123 = v112
								v126 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
								m.G0 = v14 + int32(16)
								return v126
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(0)
							v95 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v14, int32(18485424), v85, v82, v32, v16, v33, v50)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								v98 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v95)), 0, 1))) = uint8(v98)
								v111 = v85
								v112 = v95
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
										v123 = v112
										v126 = v39
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
										m.G0 = v14 + int32(16)
										return v126
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
									v123 = v112
									v126 = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
									m.G0 = v14 + int32(16)
									return v126
								}
							}
						}
					}
				} else {
					v102 = F_alloc_root(m, l0, v49+int32(1))
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						if v102 == int32(0) {
							v111 = int32(0)
							v112 = v49
						} else {
							if v49 != 0 {
								base.MemoryCopy(m, v102, v16, v49)
							} else {
							}
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v49)), 0, 1))) = uint8(v109)
							v111 = v102
							v112 = v49
						}
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
						if v113 == int32(1) {
							v116 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							F_my_free(m, v118)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
								v123 = v112
								v126 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
								m.G0 = v14 + int32(16)
								return v126
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
							v123 = v112
							v126 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
							m.G0 = v14 + int32(16)
							return v126
						}
					}
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485528, 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18485424), v16, v34, l1)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v49 = v47
					v50 = l1
					v51 = int32(18485424)
					v53 = v14 + int32(12)
					v54 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v54
					if v32 == v51 {
						v79 = v54
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(16))), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485440, 0, 4)))
						if v64 == v67 {
							v79 = v54
						} else {
							if v32 == int32(18521900) {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485424, 84, 4)))
								v72 = base.I32_rem_u_s(v49, v71)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v72
								if v72 == int32(0) {
									v79 = v54
								} else {
									v79 = int32(1)
								}
							} else {
								v79 = int32(1)
							}
						}
					}
					if v79 != 0 {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485512, 0, 4)))
						v82 = v81 * v50
						v85 = F_alloc_root(m, l0, v82+int32(1))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int32(0)
						} else {
							if v85 == int32(0) {
								v111 = int32(0)
								v112 = v82
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
										v123 = v112
										v126 = v39
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
										m.G0 = v14 + int32(16)
										return v126
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
									v123 = v112
									v126 = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
									m.G0 = v14 + int32(16)
									return v126
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(0)
								v95 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v14, int32(18485424), v85, v82, v32, v16, v33, v50)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									v98 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v95)), 0, 1))) = uint8(v98)
									v111 = v85
									v112 = v95
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
									if v113 == int32(1) {
										v116 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										F_my_free(m, v118)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
											v123 = v112
											v126 = v39
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
											m.G0 = v14 + int32(16)
											return v126
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
										v123 = v112
										v126 = v39
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
										m.G0 = v14 + int32(16)
										return v126
									}
								}
							}
						}
					} else {
						v102 = F_alloc_root(m, l0, v49+int32(1))
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return int32(0)
						} else {
							if v102 == int32(0) {
								v111 = int32(0)
								v112 = v49
							} else {
								if v49 != 0 {
									base.MemoryCopy(m, v102, v16, v49)
								} else {
								}
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v49)), 0, 1))) = uint8(v109)
								v111 = v102
								v112 = v49
							}
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
									v123 = v112
									v126 = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
									m.G0 = v14 + int32(16)
									return v126
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v111
								v123 = v112
								v126 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18485424)
								m.G0 = v14 + int32(16)
								return v126
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL19bkah_range_seq_nextPvP18st_key_multi_range(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v11 = base.B2i32(v9 == v10)
	if v9 == v10 {
		v80 = int32(4)
		v85 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v80)), 0, 4))) = v85
		v89 = v11
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v16 = v9 - v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v16
		v18 = int32(1)
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
		if v19 == v18 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			switch v23 - int32(1) {
			case 0:
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v29 = v26
			case 1:
				v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
				v29 = v27
			default:
				v29 = int32(0)
			case 3:
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v29 = v28
			}
			v33 = v29 + v22
		} else {
			v33 = v16
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v33
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v35
		if v35 == int32(0) {
			v89 = v18
		} else {
			v39 = int32(0)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 564, 4)))
			if v41 != 0 {
				v43 = int32(1)
				v54 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v41-v43))%64))^int32(-1))<<(uint(v43)%32) | v43
			} else {
				v54 = v39
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v54
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v54
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(3)
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v61
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v67 = v63 + v64 - v66
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			switch v66 - int32(1) {
			case 0:
				v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
				v74 = v71
			case 1:
				v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
				v74 = v72
			default:
				v74 = v39
			case 3:
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
				v74 = v73
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v68 + v74
			v80 = int32(36)
			v85 = int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v80)), 0, 4))) = v85
			v89 = v11
		}
	}
	return v89
}
func F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v188 int64
	_ = v188
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v405 int32
	_ = v405
	var v424 int32
	_ = v424
	var v432 int32
	_ = v432
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v468 int64
	_ = v468
	var v476 int32
	_ = v476
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	v17 = m.G0
	v19 = v17 - int32(128)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 1))))
	if v22 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v19 + int32(128)
	return v526
L2:
	;
	if v42 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v42 = v40
	goto L2
L4:
	;
	v25 = l1
	goto L7
L5:
	;
	goto L6
L6:
	;
	v40 = int32(0)
	goto L3
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 244, 4)))
	if v26 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v42 = int32(1)
	goto L2
L10:
	;
	goto L11
L11:
	;
	v30 = int32(1)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 320, 4)))
	if v32 != v30 {
		v40 = v30
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 324, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 576, 1))))
	if v36 != 0 {
		v25 = v35
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = int32(8724927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v45
	F_my_error(m, int32(1471), int32(0), v19+int32(80))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v59 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	return int32(0)
L18:
	;
	v526 = int32(-1)
	goto L1
L19:
	;
	v252 = F__Z17check_key_in_viewP3THDP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L17
	} else {
		goto L62
	}
L20:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 132, 4)))
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9948, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 496, 4))) = v131 | int32(131072)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 52, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 76, 1))))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 76, 1))) = uint8(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 52, 4))) = l1
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	if v146&int32(1) != 0 {
		goto L39
	} else {
		goto L40
	}
L21:
	;
	if v58 == int32(0) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v58 == v59 {
		goto L20
	} else {
		goto L37
	}
L24:
	;
	if v21 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v66
	F_my_error(m, int32(1394), int32(0), v19+int32(32))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L17
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 620, 4)))
	if v78 != v58 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v526 = int32(-1)
	goto L1
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 688, 4)))
	v82 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v82
	F_my_error(m, int32(1136), int32(0), v19+int32(48))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L17
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 340, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	if v94 == int32(0) {
		goto L19
	} else {
		goto L33
	}
L32:
	;
	v526 = int32(-1)
	goto L1
L33:
	;
	v104 = int32(base.Ui32(v94+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v104 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	base.MemoryFill(m, v105, int32(255), v104)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109 ^ int64(-1)
	goto L19
L37:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 688, 4)))
	v116 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 64, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v116
	F_my_error(m, int32(1136), int32(0), v19-int32(-64))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v526 = int32(-1)
	goto L1
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v160 = v149
	goto L42
L40:
	;
	goto L41
L41:
	;
	v188 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v188
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 8))) = v188
	v195 = int32(0)
	v199 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, l0, v19+int32(24), l2, int32(3), v195, v195, v195, int32(11))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L17
	} else {
		goto L48
	}
L42:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v166 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 48, 4)))
	m.T0[v168].(func(*base.Module, int32))(m, v166)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L17
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v160 = v171
	goto L42
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v138
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 76, 1))) = uint8(v137)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 52, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4))) = v135
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 132, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 496, 4))) = v208 & int32(-131073)
	v212 = int32(-1)
	if v199 != 0 {
		v526 = v212
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	v214 = int32(5)
	if v213&v214 == v214 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if l5 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if l4 == int32(0) {
		goto L19
	} else {
		goto L58
	}
L53:
	;
	v219 = int32(0)
	goto L55
L54:
	;
	v219 = l3
	goto L55
L55:
	;
	v221 = F__ZL24check_view_single_updateR4ListI4ItemEPS1_P10TABLE_LISTPyb(m, l2, v219, l1, l6, int32(1))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L17
	} else {
		goto L56
	}
L56:
	;
	if v221 != 0 {
		v526 = v212
		goto L1
	} else {
		goto L57
	}
L57:
	;
	goto L52
L58:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9948, 4)))
	if v225 == int32(0) {
		goto L19
	} else {
		goto L59
	}
L59:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v228
	F_my_error(m, int32(1110), int32(0), v19+int32(16))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L17
	} else {
		goto L60
	}
L60:
	;
	v526 = v212
	goto L1
L61:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = int32(8724927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v510
	F_my_error(m, int32(1471), int32(0), v19)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L17
	} else {
		goto L108
	}
L62:
	;
	if v252 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v254 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v526 = int32(0)
	goto L1
L65:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 132, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 368, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 588, 4)))
	v270 = F_alloc_root(m, v260, int32(base.Ui32(v263+int32(63))>>(uint(int32(3))%32))&int32(536870904))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L17
	} else {
		goto L66
	}
L66:
	;
	if v270 == int32(0) {
		goto L61
	} else {
		goto L67
	}
L67:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 588, 4)))
	v279 = F_my_bitmap_init(m, v19+int32(104), v270, v278)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L17
	} else {
		goto L68
	}
L68:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v287 = int32(base.Ui32(v281+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v287 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	base.MemoryFill(m, v288, int32(0), v287)
	goto L71
L70:
	;
	goto L71
L71:
	;
	v291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 620, 1))) = uint8(v291)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(1)
	if v258 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v302 = v259
	goto L75
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v274
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v432 = v424
	goto L98
L75:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 68, 1))))
	if v315&int32(4) == int32(0) {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	goto L74
L77:
	;
	v405 = v302 + int32(12)
	if v405 != v259+v258*int32(12) {
		v302 = v405
		goto L75
	} else {
		goto L97
	}
L78:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 152, 4)))
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 88, 1))))
	if v382 == int32(15) {
		goto L94
	} else {
		goto L95
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v274
	goto L61
L80:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 44, 4)))
	v322 = m.T0[v321].(func(*base.Module, int32, int32, int32) int32)(m, v314, l0, v302)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L17
	} else {
		goto L83
	}
L81:
	;
	v325 = v314
	goto L82
L82:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 712, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32) int32)(m, v325)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L17
	} else {
		goto L85
	}
L83:
	;
	if v322 != 0 {
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v325 = v324
	goto L82
L85:
	;
	if v328 != 0 {
		goto L78
	} else {
		goto L86
	}
L86:
	;
	v333 = l2
	goto L87
L87:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
	if v347 == int32(0) {
		goto L77
	} else {
		goto L89
	}
L88:
	;
	goto L79
L89:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 396, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v347)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L17
	} else {
		goto L90
	}
L90:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 712, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32) int32)(m, v352)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L17
	} else {
		goto L91
	}
L91:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 712, 4)))
	v361 = m.T0[v360].(func(*base.Module, int32) int32)(m, v358)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L17
	} else {
		goto L92
	}
L92:
	;
	if v356 != v361 {
		v333 = v346
		goto L87
	} else {
		goto L93
	}
L93:
	;
	goto L88
L94:
	;
	v385 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 620, 1))) = uint8(v385)
	goto L96
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = v328
	goto L77
L97:
	;
	goto L76
L98:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	if v441 == int32(0) {
		goto L64
	} else {
		goto L100
	}
L100:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 396, 4)))
	v446 = m.T0[v445].(func(*base.Module, int32) int32)(m, v441)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L17
	} else {
		goto L101
	}
L101:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 712, 4)))
	v450 = m.T0[v449].(func(*base.Module, int32) int32)(m, v446)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L17
	} else {
		goto L102
	}
L102:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 152, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 12, 4)))
	if v261 == v453 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 100, 2))))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(104))), 0, 4)))
	v465 = v460 + int32(base.Ui32(v457)>>(uint(int32(3))%32))&int32(536870904)
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 8)))
	v468 = base.I64_extend_i32_u(v457)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 8))) = v466 | int64(1)<<(uint(v468)%64)
	goto L106
L104:
	;
	goto L105
L105:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v432 = v476
	goto L98
L106:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v466)>>(uint(v468)%64)))&int32(1) != 0 {
		goto L61
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v526 = int32(-1)
	goto L1
}
func F__ZL19compare_order_listsP10SQL_I_ListI8st_orderEiS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	if l0 == l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v14 == int32(0) {
		v129 = v14
		v131 = v13
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if int32(0) < v144 {
		goto L57
	} else {
		goto L58
	}
L5:
	;
	if v129 != 0 {
		goto L51
	} else {
		goto L52
	}
L6:
	;
	if v13 == int32(0) {
		v129 = v14
		v131 = v13
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = v14
	v22 = v13
	goto L8
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 396, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v129 = v126
	v131 = v125
	goto L5
L10:
	;
	return int32(0)
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 284, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v39 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v41 != 0 {
		v20 = v41
		goto L8
	} else {
		goto L16
	}
L14:
	;
	v43 = v20
	goto L15
L15:
	;
	v46 = v22
	goto L18
L16:
	;
	v43 = int32(0)
	goto L15
L17:
	;
	if v39 != 0 {
		v129 = v43
		v131 = v46
		goto L5
	} else {
		goto L24
	}
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 396, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v129 = v43
	v131 = int32(0)
	goto L5
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 284, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	if v61 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v65 != 0 {
		v46 = v65
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v68 == v70 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v126 == int32(0) {
		v129 = v126
		v131 = v125
		goto L5
	} else {
		goto L49
	}
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	if v72 == v73 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 396, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v68)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L10
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 396, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 112, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L33
	}
L32:
	;
	if v112 != 0 {
		v144 = v112
		goto L4
	} else {
		goto L44
	}
L33:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 112, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v83)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L10
	} else {
		goto L34
	}
L34:
	;
	if v87|v91 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 152, 4)))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 100, 2))))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 152, 4)))
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 100, 2))))
	v112 = v97 - v99
	goto L32
L36:
	;
	goto L37
L37:
	;
	v101 = int32(0)
	if base.B2i32(v87 != v101)^base.B2i32(v91 != v101) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(-2)
L39:
	;
	goto L40
L40:
	;
	if l1 != l3 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v144 = l1 - l3
	goto L4
L42:
	;
	goto L43
L43:
	;
	v111 = base.I32_div_s(v77-v83, int32(80))
	v112 = v111
	goto L32
L44:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	if v113 == v114 {
		goto L25
	} else {
		goto L45
	}
L45:
	;
	if v114 < v113 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v119 = int32(2)
	goto L48
L47:
	;
	v119 = int32(-2)
	goto L48
L48:
	;
	return v119
L49:
	;
	if v125 != 0 {
		v20 = v126
		v22 = v125
		goto L8
	} else {
		goto L50
	}
L50:
	;
	goto L9
L51:
	;
	return int32(1)
L52:
	;
	goto L53
L53:
	;
	if v131 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v142 = int32(-1)
	goto L56
L55:
	;
	v142 = int32(0)
	goto L56
L56:
	;
	return v142
L57:
	;
	v149 = int32(2)
	goto L59
L58:
	;
	v149 = int32(-2)
	goto L59
L59:
	;
	return v149
}
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	goto L4
L1:
	;
	m.G0 = v8 + int32(528)
	return v61
L2:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	if v49 == int32(0) {
		v61 = v25
		goto L1
	} else {
		goto L19
	}
L3:
	;
	v46 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, l0, l1, l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L16
	} else {
		goto L18
	}
L4:
	;
	v13 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873196), v8+int32(16))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	if v13 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v20 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873372), v8+int32(16))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	v22 = v13
	goto L10
L10:
	;
	if v22 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v22 = v20
	goto L10
L12:
	;
	v25 = int32(47)
	if v22 == v25 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
	if v29 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(16)
	F__Z15sql_print_errorPKcz(m, int32(8517140), v8)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L2
L16:
	;
	return int32(0)
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v61 = v46
	goto L1
L19:
	;
	v56 = v49
	goto L20
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v48, v56)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L16
	} else {
		goto L22
	}
L21:
	;
	v61 = v25
	goto L1
L22:
	;
	if v57 != 0 {
		v56 = v57
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
}
func F__ZL19innobase_kill_queryP10handlertonP3THD15thd_kill_levels(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v7<<(uint(int32(5))%32))), 7552, 4)))
	if v11 != 0 {
		v15 = int32(27587712)
		v16 = F___pthread_mutex_lock(m, v15)
		mBase = m.M
		v18 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(128), 4)))))
		if v18 != 0 {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1438, 1))))
			if v19 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1496, 4))) = int32(12)
				F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m, v11, v18)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					F__ZN10lock_sys_t14deadlock_checkEv(m)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return
					} else {
						v28 = F___pthread_mutex_unlock(m, v15)
						mBase = m.M
						return
					}
				}
			} else {
				F__ZN10lock_sys_t14deadlock_checkEv(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					v28 = F___pthread_mutex_unlock(m, v15)
					mBase = m.M
					return
				}
			}
		} else {
			v28 = F___pthread_mutex_unlock(m, v15)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
