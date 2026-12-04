package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria18get_auto_incrementEyyyPyS0_(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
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
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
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
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int64
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	v13 = m.G0
	v15 = v13 - int32(2528)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 692, 4)))
	if v19 == int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		F_maria_status(m, v22, v15, int32(64))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v26
			v144 = v26
			v145 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
			m.G0 = v15 + int32(2528)
			return
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 688, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 540, 4)))
		if v31 == int32(0) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v48*int32(120))), 72, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 4)))
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v53*int32(28))), 24, 1))))
			if v57&int32(128) != 0 {
				v60 = int32(0)
			} else {
				v60 = int32(6)
			}
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
			if v62&int32(8) == int32(0) {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
				v71 = F_maria_extra(m, v67, int32(7), int32(0))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return
				} else {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v68
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4)))
					v79 = v77
					v80 = v75
					v81 = v78
					v82 = v76
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
					F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return
					} else {
						v91 = int64(1)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
						if v98 != 0 {
							v100 = int32(1)
							v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
						} else {
							v112 = int32(0)
						}
						v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return
						} else {
							if v113 == int32(0) {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
								v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return
								} else {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
									v133 = v126 + int64(1)
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
									v140 = F_maria_extra(m, v136, int32(8), int32(0))
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
										v144 = v133
										v145 = v91
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
										m.G0 = v15 + int32(2528)
										return
									}
								}
							} else {
								v133 = v91
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
								v140 = F_maria_extra(m, v136, int32(8), int32(0))
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
									v144 = v133
									v145 = v91
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
									m.G0 = v15 + int32(2528)
									return
								}
							}
						}
					}
				}
			} else {
				v79 = v47
				v80 = v45
				v81 = v48
				v82 = v46
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
				F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return
				} else {
					v91 = int64(1)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
					if v98 != 0 {
						v100 = int32(1)
						v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
					} else {
						v112 = int32(0)
					}
					v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						return
					} else {
						if v113 == int32(0) {
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
							v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								return
							} else {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
								v133 = v126 + int64(1)
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
								v140 = F_maria_extra(m, v136, int32(8), int32(0))
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
									v144 = v133
									v145 = v91
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
									m.G0 = v15 + int32(2528)
									return
								}
							}
						} else {
							v133 = v91
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
							v140 = F_maria_extra(m, v136, int32(8), int32(0))
							mBase = m.M
							v141 = m.ExcPending
							if v141 != 0 {
								return
							} else {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
								v144 = v133
								v145 = v91
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
								m.G0 = v15 + int32(2528)
								return
							}
						}
					}
				}
			}
		} else {
			v36 = v31 + v29*int32(340)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			if v37 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v48*int32(120))), 72, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 4)))
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v53*int32(28))), 24, 1))))
				if v57&int32(128) != 0 {
					v60 = int32(0)
				} else {
					v60 = int32(6)
				}
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
				if v62&int32(8) == int32(0) {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
					v71 = F_maria_extra(m, v67, int32(7), int32(0))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v68
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4)))
						v79 = v77
						v80 = v75
						v81 = v78
						v82 = v76
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
						F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return
						} else {
							v91 = int64(1)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
							if v98 != 0 {
								v100 = int32(1)
								v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
							} else {
								v112 = int32(0)
							}
							v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return
							} else {
								if v113 == int32(0) {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
									v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
										v133 = v126 + int64(1)
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
										v140 = F_maria_extra(m, v136, int32(8), int32(0))
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
											v144 = v133
											v145 = v91
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
											m.G0 = v15 + int32(2528)
											return
										}
									}
								} else {
									v133 = v91
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
									v140 = F_maria_extra(m, v136, int32(8), int32(0))
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
										v144 = v133
										v145 = v91
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
										m.G0 = v15 + int32(2528)
										return
									}
								}
							}
						}
					}
				} else {
					v79 = v47
					v80 = v45
					v81 = v48
					v82 = v46
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
					F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return
					} else {
						v91 = int64(1)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
						if v98 != 0 {
							v100 = int32(1)
							v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
						} else {
							v112 = int32(0)
						}
						v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return
						} else {
							if v113 == int32(0) {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
								v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return
								} else {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
									v133 = v126 + int64(1)
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
									v140 = F_maria_extra(m, v136, int32(8), int32(0))
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
										v144 = v133
										v145 = v91
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
										m.G0 = v15 + int32(2528)
										return
									}
								}
							} else {
								v133 = v91
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
								v140 = F_maria_extra(m, v136, int32(8), int32(0))
								mBase = m.M
								v141 = m.ExcPending
								if v141 != 0 {
									return
								} else {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
									v144 = v133
									v145 = v91
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
									m.G0 = v15 + int32(2528)
									return
								}
							}
						}
					}
				}
			} else {
				F_reset_tree(m, v36)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v48*int32(120))), 72, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 696, 4)))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v53*int32(28))), 24, 1))))
					if v57&int32(128) != 0 {
						v60 = int32(0)
					} else {
						v60 = int32(6)
					}
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
					if v62&int32(8) == int32(0) {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
						v71 = F_maria_extra(m, v67, int32(7), int32(0))
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v68
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4)))
							v79 = v77
							v80 = v75
							v81 = v78
							v82 = v76
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
							F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								v91 = int64(1)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
								if v98 != 0 {
									v100 = int32(1)
									v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
								} else {
									v112 = int32(0)
								}
								v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return
								} else {
									if v113 == int32(0) {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
										v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return
										} else {
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
											v133 = v126 + int64(1)
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
											v140 = F_maria_extra(m, v136, int32(8), int32(0))
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return
											} else {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
												v144 = v133
												v145 = v91
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
												m.G0 = v15 + int32(2528)
												return
											}
										}
									} else {
										v133 = v91
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
										v140 = F_maria_extra(m, v136, int32(8), int32(0))
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
											v144 = v133
											v145 = v91
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
											m.G0 = v15 + int32(2528)
											return
										}
									}
								}
							}
						}
					} else {
						v79 = v47
						v80 = v45
						v81 = v48
						v82 = v46
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 692, 4)))
						F__Z8key_copyPhPKhPK6st_keyjb(m, v15, v83, v82+v81*int32(120), v87, int32(0))
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return
						} else {
							v91 = int64(1)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 688, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 696, 4)))
							if v98 != 0 {
								v100 = int32(1)
								v112 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v98-v100))%64))^int32(-1))<<(uint(v100)%32) | v100
							} else {
								v112 = int32(0)
							}
							v113 = F_maria_rkey(m, v93, v95, v97, v15, v112, v60)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return
							} else {
								if v113 == int32(0) {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 640, 4)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v120 + v121
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 116, 4)))
									v126 = m.T0[v125].(func(*base.Module, int32) int64)(m, v118)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v128 - v120
										v133 = v126 + int64(1)
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
										v140 = F_maria_extra(m, v136, int32(8), int32(0))
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
											v144 = v133
											v145 = v91
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
											m.G0 = v15 + int32(2528)
											return
										}
									}
								} else {
									v133 = v91
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
									v140 = F_maria_extra(m, v136, int32(8), int32(0))
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137
										v144 = v133
										v145 = v91
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v144
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v145
										m.G0 = v15 + int32(2528)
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
func F__ZN8ha_maria19index_read_last_mapEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 852, 4)))
	m.T0[v7].(func(*base.Module, int32, int32))(m, l0, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v15 = F_maria_rkey(m, v12, l1, v13, l2, l3, int32(6))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__ZN8ha_maria21multi_range_read_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN10DsMrr_impl10dsmrr_nextEPPv(m, l0+int32(1280), l1)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN8ha_maria8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if l1 != 0 {
		v4 = F_maria_scan_init(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return int32(0)
		} else {
			return v4
		}
	} else {
		v9 = F_maria_reset(m, v3)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F__ZN8ha_mariaC2EP10handlertonP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v88 int32
	_ = v88
	v4, v4__h = 0x0, 0x0
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v5
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = l0
	base.MemoryFill(m, l0+int32(144), v5, int32(68))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v9
	base.Simd_p_v128_store(m, l0, int32(216), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8))) = int64(8192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = int64(34359738432)
	v48, v48__h = 0xffffffffffffffff, 0x4000000040
	base.Simd_p_v128_store(m, l0, int32(376), v48, v48__h)
	base.Simd_p_v128_store(m, l0, int32(400), v4, v4__h)
	base.Simd_p_v128_store(m, l0, int32(416), v4, v4__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 8))) = int64(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 8))) = v9
	base.Simd_p_v128_store(m, l0, int32(1096), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 8))) = int64(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 2))) = uint16(v5)
	base.MemoryFill(m, l0+int32(432), v5, int32(632))
	base.Simd_p_v128_store(m, l0, int32(1224), v4, v4__h)
	v88 = int32(16002992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = int32(16003112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(16945356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4))) = int32(16945500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = int32(16945588)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = v5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 8))) = int64(176665231764881)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16006048)
	return l0
}
